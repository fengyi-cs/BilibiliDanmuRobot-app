<template>
    <n-card :title="t('views.botAccounts.title')" :bordered="false">
        <template #header-extra>
            <n-space>
                <n-button :loading="store.loading" @click="handleRefresh" data-testid="bot-refresh">{{ t('views.botAccounts.refresh') }}</n-button>
                <n-button type="primary" :disabled="store.loading" @click="openCreateModal" data-testid="bot-create">
                    {{ t('views.botAccounts.newBotAccount') }}
                </n-button>
            </n-space>
        </template>

        <n-data-table
            :columns="columns"
            :data="store.items"
            :loading="store.loading"
            :row-key="(row) => row.id"
        />

        <!-- Create modal -->
        <n-modal v-model:show="showCreate" preset="card" :title="t('views.botAccounts.newBotAccountTitle')" style="width: 520px">
            <n-form :show-label="false">
                <n-form-item>
                    <n-input
                        v-model:value="createAlias"
                        :placeholder="t('views.botAccounts.aliasPlaceholder')"
                        clearable
                        :disabled="store.loading"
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
                        {{ t('views.botAccounts.confirm') }}
                    </n-button>
                </n-space>
            </template>
        </n-modal>

        <!-- Bind QR modal -->
        <n-modal v-model:show="showBind" preset="card" :title="bindModalTitle" style="width: 560px">
            <n-space vertical size="large">
                <n-space justify="space-between" align="center">
                    <n-text depth="3">{{ t('views.botAccounts.state') }}: {{ pollStateLabel }}</n-text>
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
    </n-card>
</template>

<script setup lang="ts">
import { computed, h, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import {
    NButton,
    NCard,
    NDataTable,
    NEmpty,
    NForm,
    NFormItem,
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
import type { DataTableColumns } from 'naive-ui';

import { startBotAccountBind, pollBotAccountBind } from '../api/botAccounts';
import type { BotAccount, BotCookieStatus } from '../api/types';
import { useQrCodeScan } from '../composables/useQrCodeScan';
import { useBotAccountsStore } from '../stores/botAccounts';

const store = useBotAccountsStore();
const message = useMessage();
const { t } = useI18n();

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
        await store.create(alias);
        message.success(t('views.botAccounts.createdSuccess'));
        showCreate.value = false;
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
            } catch (e) {
                message.error(normalizeErrorMessage(e, t('views.botAccounts.refreshFailed')));
            }
        } else if (state === 'expired') {
            message.warning(t('views.botAccounts.qrExpired'));
        }
    },
    { flush: 'post' },
);

// Table actions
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

const columns: DataTableColumns<BotAccount> = [
    {
        title: () => t('views.botAccounts.alias'),
        key: 'alias',
        width: 180,
        ellipsis: { tooltip: true },
    },
    {
        title: () => t('views.botAccounts.cookie'),
        key: 'cookieStatus',
        width: 110,
        render(row) {
            const tag = cookieStatusTag(row.cookieStatus);
            return h(NTag, { type: tag.type, size: 'small', bordered: false }, { default: () => tag.label });
        },
    },
    {
        title: () => t('views.botAccounts.biliUid'),
        key: 'biliUid',
        width: 120,
        render(row) {
            return row.biliUid ?? '-';
        },
    },
    {
        title: () => t('views.botAccounts.biliUsername'),
        key: 'biliUsername',
        width: 180,
        ellipsis: { tooltip: true },
        render(row) {
            return row.biliUsername || '-';
        },
    },
    {
        title: () => t('views.botAccounts.created'),
        key: 'createdAt',
        width: 200,
        render(row) {
            return formatUnixLike(row.createdAt);
        },
    },
    {
        title: () => t('views.botAccounts.updated'),
        key: 'updatedAt',
        width: 200,
        render(row) {
            return formatUnixLike(row.updatedAt);
        },
    },
    {
        title: () => t('views.botAccounts.actions'),
        key: 'actions',
        width: 180,
        render(row) {
            return h(
                NSpace,
                { size: 8 },
                {
                    default: () => [
                        h(
                            NButton,
                            {
                                size: 'small',
                                type: 'primary',
                                disabled: store.loading,
                                onClick: () => {
                                    void openBindModal(row);
                                },
                                'data-testid': 'bot-bind-' + row.id,
                            },
                            { default: () => t('views.botAccounts.bind') },
                        ),
                        h(
                            NPopconfirm,
                            {
                                onPositiveClick: () => handleDelete(row),
                            },
                            {
                                trigger: () =>
                                    h(
                                        NButton,
                                        { size: 'small', type: 'error', disabled: store.loading, 'data-testid': 'bot-delete-' + row.id },
                                        { default: () => t('views.botAccounts.delete') },
                                    ),
                                default: () => t('views.botAccounts.confirmDelete'),
                            },
                        ),
                    ],
                },
            );
        },
    },
];

onMounted(async () => {
    try {
        await store.fetch();
    } catch (e) {
        message.error(normalizeErrorMessage(e, t('views.botAccounts.fetchFailed')));
    }
});
</script>

<style scoped>
.qr-container {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 280px;
}
</style>
