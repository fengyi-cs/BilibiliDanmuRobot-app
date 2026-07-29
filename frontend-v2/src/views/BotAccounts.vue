<template>
    <div class="accounts-page page-stack">
        <section class="page-hero accounts-hero">
            <div><n-tag round :bordered="false" type="warning">{{ t('views.botAccounts.eyebrow') }}</n-tag><h1>{{ t('views.botAccounts.title') }}</h1><p>{{ t('views.botAccounts.subtitle') }}</p></div>
            <n-space>
                <n-button secondary :loading="store.loading" @click="handleRefresh" data-testid="bot-refresh">{{ t('views.botAccounts.refresh') }}</n-button>
                <n-button type="primary" size="large" :disabled="store.loading" @click="openCreateModal" data-testid="bot-create">
                    {{ t('views.botAccounts.newBotAccount') }}
                </n-button>
            </n-space>
        </section>

        <n-alert type="info" :bordered="false" class="account-tip"><template #header>{{ t('views.botAccounts.securityTitle') }}</template>{{ t('views.botAccounts.securityHint') }}</n-alert>

        <n-spin :show="store.loading">
            <n-empty v-if="!store.loading && store.items.length === 0" class="accounts-empty" :description="t('views.botAccounts.empty')">
                <template #extra><n-button type="primary" @click="openCreateModal">{{ t('views.botAccounts.createFirst') }}</n-button></template>
            </n-empty>
            <n-grid v-else cols="1 s:2 l:3" responsive="screen" :x-gap="18" :y-gap="18">
                <n-grid-item v-for="account in store.items" :key="account.id">
                    <n-card class="account-card" :bordered="false" hoverable>
                        <div class="account-card__head">
                            <div class="account-avatar">{{ (account.biliUsername || account.alias).slice(0, 1).toUpperCase() }}</div>
                            <div class="account-identity"><h3>{{ account.alias }}</h3><n-text depth="3">{{ accountIdentity(account) }}</n-text></div>
                            <n-tag size="small" round :bordered="false" :type="cookieStatusTag(account.cookieStatus).type">{{ cookieStatusTag(account.cookieStatus).label }}</n-tag>
                        </div>
                        <div class="account-meta"><span><small>{{ t('views.botAccounts.biliUid') }}</small><strong>{{ account.biliUid || '—' }}</strong></span><span><small>{{ t('views.botAccounts.updated') }}</small><strong>{{ formatUnixLike(account.updatedAt) }}</strong></span></div>
                        <template #footer>
                            <n-space justify="space-between">
                                <n-button secondary type="primary" @click="openBindModal(account)" :data-testid="`bot-bind-${account.id}`">{{ account.cookieStatus === 'bound' ? t('views.botAccounts.reauthorize') : t('views.botAccounts.scanToSignIn') }}</n-button>
                                <n-popconfirm @positive-click="handleDelete(account)"><template #trigger><n-button quaternary type="error" :data-testid="`bot-delete-${account.id}`">{{ t('views.botAccounts.delete') }}</n-button></template>{{ t('views.botAccounts.confirmDelete') }}</n-popconfirm>
                            </n-space>
                        </template>
                    </n-card>
                </n-grid-item>
            </n-grid>
        </n-spin>

        <!-- Create modal -->
        <n-modal v-model:show="showCreate" preset="card" :title="t('views.botAccounts.newBotAccountTitle')" style="width: 540px; max-width: calc(100vw - 32px)">
            <div class="modal-heading"><strong>{{ t('views.botAccounts.createDescription') }}</strong><n-text depth="3">{{ t('views.botAccounts.createHint') }}</n-text></div>
            <n-form label-placement="top">
                <n-form-item :label="t('views.botAccounts.accountLabel')">
                    <n-input
                        v-model:value="createAlias"
                        :placeholder="t('views.botAccounts.aliasPlaceholder')"
                        clearable
                        :disabled="store.loading"
                        size="large"
                        @keyup.enter="handleCreate"
                        data-testid="bot-alias-input"
                    />
                </n-form-item>
            </n-form>

            <template #footer>
                <n-space justify="end">
                    <n-button :disabled="store.loading" @click="showCreate = false">{{ t('views.botAccounts.cancel') }}</n-button>
                    <n-button
                        type="primary"
                        :loading="store.loading"
                        :disabled="store.loading || !createAlias.trim()"
                        @click="handleCreate"
                        data-testid="bot-create-confirm"
                    >
                        {{ t('views.botAccounts.createAndScan') }}
                    </n-button>
                </n-space>
            </template>
        </n-modal>

        <!-- Bind QR modal -->
        <n-modal v-model:show="showBind" preset="card" :title="bindModalTitle" style="width: 580px; max-width: calc(100vw - 32px)">
            <n-space vertical size="large">
                <div class="scan-heading"><div><strong>{{ t('views.botAccounts.scanTitle') }}</strong><n-text depth="3">{{ t('views.botAccounts.scanHint') }}</n-text></div><n-tag round :bordered="false" :type="pollState === 'error' || pollState === 'expired' ? 'warning' : 'info'">{{ pollStateLabel }}</n-tag></div>
                <n-space justify="end" align="center">
                    <n-space>
                        <n-button size="small" :loading="qrLoading" :disabled="!bindTargetId" @click="refreshQr" data-testid="bot-refresh-qr">
                            {{ t('views.botAccounts.refreshQR') }}
                        </n-button>
                        <n-button size="small" :disabled="qrLoading" @click="closeBindModal">{{ t('views.botAccounts.close') }}</n-button>
                    </n-space>
                </n-space>

                <n-spin :show="qrLoading">
                    <div class="qr-container">
                        <n-qr-code v-if="qrUrl" :value="qrUrl" :size="240" />
                        <n-empty v-else :description="t('views.botAccounts.qrNotAvailable')" />
                    </div>
                </n-spin>
            </n-space>
        </n-modal>
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import {
    NButton,
    NCard,
    NAlert,
    NEmpty,
    NForm,
    NFormItem,
    NGrid,
    NGridItem,
    NInput,
    NModal,
    NPopconfirm,
    NQrCode,
    NSpace,
    NSpin,
    NTag,
    NText,
    useMessage,
} from 'naive-ui';

import { startBotAccountBind, pollBotAccountBind } from '../api/botAccounts';
import type { BotAccount, BotCookieStatus } from '../api/types';
import { useQrCodeScan } from '../composables/useQrCodeScan';
import { useBotAccountsStore } from '../stores/botAccounts';

const store = useBotAccountsStore();
const message = useMessage();
const { t } = useI18n();
const route = useRoute();
const router = useRouter();

const normalizeErrorMessage = (e: unknown, fallback: string) => {
    if (e instanceof Error && e.message) return e.message;
    return fallback;
};

const formatUnixLike = (value: number) => {
    if (!value) return '-';
    // Backend might return seconds or milliseconds; treat anything >= 1e12 as ms.
    const ms = value >= 1_000_000_000_000 ? value : value * 1000;
    return new Date(ms).toLocaleString();
};

const cookieStatusTag = (status: BotCookieStatus) => {
    if (status === 'bound') return { type: 'success' as const, label: t('views.botAccounts.bound') };
    return { type: 'warning' as const, label: t('views.botAccounts.unbound') };
};

const accountIdentity = (account: BotAccount) => {
    if (account.biliUsername) return account.biliUsername;
    if (account.cookieStatus === 'bound') return t('views.botAccounts.signedIn');
    return t('views.botAccounts.notSignedIn');
};

// Create modal
const showCreate = ref(false);
const createAlias = ref('');

const openCreateModal = () => {
    createAlias.value = '';
    showCreate.value = true;
};

const handleCreate = async () => {
    const alias = createAlias.value.trim();
    if (!alias) {
        message.warning(t('views.botAccounts.aliasRequired'));
        return;
    }

    try {
        const created = await store.create(alias);
        message.success(t('views.botAccounts.createdSuccess'));
        showCreate.value = false;
        await openBindModal(created);
    } catch (e) {
        message.error(normalizeErrorMessage(e, t('views.botAccounts.createFailed')));
    }
};

// Bind QR modal (self-contained; does not modify store)
const showBind = ref(false);
const bindTargetId = ref<string>('');
const bindTargetAlias = ref<string>('');

const qr = useQrCodeScan({
    getQrCode: async () => {
        if (!bindTargetId.value) {
            return { code: false, msg: 'Missing bot account id' };
        }
        return await startBotAccountBind(bindTargetId.value);
    },
    pollQrCode: async (key: string) => {
        if (!bindTargetId.value) {
            return { code: false, msg: 'Missing bot account id' };
        }
        return await pollBotAccountBind(bindTargetId.value, key);
    },
});

const qrUrl = computed(() => qr.qrUrl.value);
const pollState = computed(() => qr.pollState.value);
const qrLoading = computed(() => qr.loading.value);

const bindModalTitle = computed(() => {
    const base = t('views.botAccounts.bindBotAccount');
    if (!bindTargetAlias.value) return base;
    return `${base}: ${bindTargetAlias.value}`;
});

const pollStateLabel = computed(() => {
    switch (pollState.value) {
        case 'pending':
            return t('views.botAccounts.statePending');
        case 'scanning':
            return t('views.botAccounts.stateScanning');
        case 'success':
            return t('views.botAccounts.stateSuccess');
        case 'expired':
            return t('views.botAccounts.stateExpired');
        case 'error':
            return t('views.botAccounts.stateError');
        default:
            return String(pollState.value);
    }
});

const openBindModal = async (row: BotAccount) => {
    bindTargetId.value = row.id;
    bindTargetAlias.value = row.alias;
    showBind.value = true;

    // Refresh QR immediately when opening.
    await qr.refresh();
};

const closeBindModal = () => {
    showBind.value = false;
};

const refreshQr = async () => {
    try {
        await qr.refresh();
    } catch {
        // refresh() already sets error state; keep UI responsive.
    }
};

watch(showBind, (show) => {
    if (!show) {
        qr.stop();
        bindTargetId.value = '';
        bindTargetAlias.value = '';
    }
});

watch(
    pollState,
    async (state, prev) => {
        if (!showBind.value) return;
        if (state === prev) return;

        if (state === 'success') {
            message.success(t('views.botAccounts.bindSuccess'));
            showBind.value = false;
            try {
                await store.fetch();
                if (typeof route.query.returnTo === 'string') await router.push(route.query.returnTo);
            } catch (e) {
                message.error(normalizeErrorMessage(e, t('views.botAccounts.refreshFailed')));
            }
        } else if (state === 'expired') {
            message.warning(t('views.botAccounts.qrExpired'));
        }
    },
    { flush: 'post' },
);

const handleDelete = async (row: BotAccount) => {
    try {
        await store.remove(row.id);
        message.success(t('views.botAccounts.deleted'));
    } catch (e) {
        message.error(normalizeErrorMessage(e, t('views.botAccounts.deleteFailed')));
    }
};

const handleRefresh = async () => {
    try {
        await store.fetch();
        message.success(t('views.botAccounts.refreshed'));
    } catch (e) {
        message.error(normalizeErrorMessage(e, t('views.botAccounts.refreshFailed')));
    }
};

onMounted(async () => {
    try {
        await store.fetch();
        if (route.query.create === '1') openCreateModal();
    } catch (e) {
        message.error(normalizeErrorMessage(e, t('views.botAccounts.fetchFailed')));
    }
});
</script>

<style scoped>
.accounts-page { max-width: 1180px; margin: 0 auto; }
.accounts-hero { background: linear-gradient(135deg, rgba(240,160,32,.12), rgba(251,114,153,.08)); }
.account-tip { border-radius: 14px; }
.accounts-empty { padding: 80px 24px; border: 1px dashed var(--border-color); border-radius: 18px; background: var(--surface-color); }
.account-card { height: 100%; border: 1px solid var(--border-color); }
.account-card__head { display: flex; align-items: center; gap: 12px; }.account-avatar { width: 46px; height: 46px; display: grid; place-items: center; flex: 0 0 46px; border-radius: 15px; color: #d98910; background: #fff4df; font-size: 18px; font-weight: 800; }.account-identity { min-width: 0; flex: 1; }.account-identity h3 { margin: 0 0 3px; }
.account-meta { display: grid; grid-template-columns: 1fr 1.5fr; gap: 12px; margin: 22px 0 8px; padding: 14px; border-radius: 12px; background: var(--subtle-color); }.account-meta small,.account-meta strong { display: block; }.account-meta small { color: var(--muted-color); margin-bottom: 3px; }.account-meta strong { font-size: 12px; }
.modal-heading { margin-bottom: 20px; }.modal-heading strong,.modal-heading .n-text,.scan-heading strong,.scan-heading .n-text { display: block; }.modal-heading .n-text,.scan-heading .n-text { margin-top: 4px; }
.scan-heading { display: flex; align-items: center; justify-content: space-between; gap: 20px; }
.qr-container {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 280px;
}
</style>
