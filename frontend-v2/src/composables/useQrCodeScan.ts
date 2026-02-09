import { onUnmounted, ref } from 'vue';
import type { Envelope, QrCodeData, QrPollData, QrPollState } from '../api/types';

export type QrCodeScanApi = {
    getQrCode: () => Promise<Envelope<QrCodeData>>;
    pollQrCode: (key: string) => Promise<Envelope<QrPollData>>;
};

export type UseQrCodeScanOptions = {
    intervalMs?: number;
};

function isEnvelope<T>(value: unknown): value is Envelope<T> {
    return !!value && typeof value === 'object' && typeof (value as Envelope<T>).code === 'boolean';
}

function isQrPollState(value: unknown): value is QrPollState {
    return (
        value === 'pending' ||
        value === 'scanning' ||
        value === 'success' ||
        value === 'expired' ||
        value === 'error'
    );
}

// Polling-based QR-code login/bind flow.
// - Inject API functions so this composable stays reusable and testable.
// - Network errors do not stop polling; malformed envelopes do.
export function useQrCodeScan(api: QrCodeScanApi, options: UseQrCodeScanOptions = {}) {
    const qrUrl = ref<string>('');
    const qrKey = ref<string>('');
    const pollState = ref<QrPollState>('pending');
    const loading = ref<boolean>(false);

    let timer: ReturnType<typeof setInterval> | undefined;
    let pollEpoch = 0;
    let pollInFlight = false;
    let pollInFlightEpoch = 0;

    const stopPolling = () => {
        if (timer !== undefined) {
            clearInterval(timer);
            timer = undefined;
        }
    };

    const startPolling = () => {
        stopPolling();

        const intervalMs = options.intervalMs ?? 3000;
        if (!qrKey.value) return;

        const myEpoch = pollEpoch;

        timer = setInterval(async () => {
            if (!qrKey.value) return;

            if (pollInFlight && pollInFlightEpoch === myEpoch) return;
            pollInFlight = true;
            pollInFlightEpoch = myEpoch;

            const key = qrKey.value;

            try {
                const resp = await api.pollQrCode(key);

                // Ignore stale responses from an older epoch or old key.
                if (pollEpoch !== myEpoch || qrKey.value !== key) return;

                if (!isEnvelope<QrPollData>(resp) || !resp.data) {
                    pollState.value = 'error';
                    stopPolling();
                    return;
                }

                // Envelope is well-formed but indicates backend error: keep polling.
                if (!resp.code) {
                    pollState.value = 'error';
                    return;
                }

                const nextState = resp.data.state;
                if (!isQrPollState(nextState)) {
                    pollState.value = 'error';
                    stopPolling();
                    return;
                }

                pollState.value = nextState;
                if (nextState === 'success' || nextState === 'expired') {
                    stopPolling();
                }
            } catch {
                // Network/transport error: do not stop polling.
                if (pollEpoch !== myEpoch || qrKey.value !== key) return;
                pollState.value = 'error';
            } finally {
                if (pollInFlightEpoch === myEpoch) {
                    pollInFlight = false;
                }
            }
        }, intervalMs);
    };

    const refresh = async () => {
        stopPolling();

        // Invalidate any in-flight poll/get responses.
        pollEpoch += 1;
        const myEpoch = pollEpoch;

        pollInFlight = false;
        pollInFlightEpoch = myEpoch;

        loading.value = true;
        try {
            const resp = await api.getQrCode();

            if (pollEpoch !== myEpoch) return;

            if (!isEnvelope<QrCodeData>(resp) || !resp.code || !resp.data) {
                qrUrl.value = '';
                qrKey.value = '';
                pollState.value = 'error';
                return;
            }

            qrUrl.value = resp.data.url;
            qrKey.value = resp.data.key;
            pollState.value = 'pending';

            startPolling();
        } catch {
            if (pollEpoch !== myEpoch) return;
            qrUrl.value = '';
            qrKey.value = '';
            pollState.value = 'error';
        } finally {
            if (pollEpoch === myEpoch) {
                loading.value = false;
            }
        }
    };

    const stop = () => {
        stopPolling();
        pollEpoch += 1;
    };

    onUnmounted(() => {
        stopPolling();
        pollEpoch += 1;
    });

    return {
        qrUrl,
        qrKey,
        pollState,
        loading,
        refresh,
        stop,
    };
}
