<template>
    <n-card :title="t('views.aiTemplates.title')" :bordered="false">
        <template #header-extra>
            <n-space>
                <n-button :loading="store.loading" @click="handleRefresh" data-testid="ai-refresh">
                    {{ t('views.aiTemplates.refresh') }}
                </n-button>
                <n-button type="primary" :disabled="store.loading" @click="openCreateModal" data-testid="ai-create">
                    {{ t('views.aiTemplates.newTemplate') }}
                </n-button>
            </n-space>
        </template>

        <n-data-table
            :columns="columns"
            :data="store.items"
            :loading="store.loading"
            :row-key="(row) => row.id"
        />

        <!-- Create / Edit modal -->
        <n-modal v-model:show="showModal" preset="card" :title="modalTitle" style="width: 640px">
            <n-form :model="form" label-placement="top">
                <n-form-item :label="t('views.aiTemplates.fieldName')" required>
                    <n-input
                        v-model:value="form.name"
                        :placeholder="t('views.aiTemplates.fieldName')"
                        clearable
                        data-testid="ai-field-name"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldProvider')" required>
                    <n-select
                        v-model:value="form.provider"
                        :options="providerOptions"
                        data-testid="ai-field-provider"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldApiUrl')">
                    <n-input
                        v-model:value="form.apiUrl"
                        placeholder="https://api.openai.com/v1"
                        clearable
                        data-testid="ai-field-apiurl"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldApiToken')">
                    <n-input
                        v-model:value="form.apiToken"
                        type="password"
                        show-password-on="click"
                        placeholder="sk-..."
                        data-testid="ai-field-apitoken"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldModel')">
                    <n-input
                        v-model:value="form.model"
                        placeholder="gpt-4o-mini"
                        clearable
                        data-testid="ai-field-model"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldTemperature')">
                    <n-input-number
                        v-model:value="form.temperature"
                        :min="0"
                        :max="2"
                        :step="0.1"
                        style="width: 100%"
                        data-testid="ai-field-temperature"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldMaxTokens')">
                    <n-input-number
                        v-model:value="form.maxTokens"
                        :min="0"
                        style="width: 100%"
                        data-testid="ai-field-maxtokens"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldPrompt')">
                    <n-input
                        v-model:value="form.prompt"
                        type="textarea"
                        :rows="4"
                        :placeholder="t('views.aiTemplates.fieldPromptPlaceholder')"
                        data-testid="ai-field-prompt"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldMemoryEnabled')">
                    <n-switch v-model:value="form.memoryEnabled" data-testid="ai-field-memory" />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldQpsLimit')">
                    <n-input-number
                        v-model:value="form.qpsLimit"
                        :min="0"
                        :step="0.1"
                        style="width: 100%"
                        data-testid="ai-field-qpslimit"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldUserCooldownSec')">
                    <n-input-number
                        v-model:value="form.userCooldownSec"
                        :min="0"
                        style="width: 100%"
                        data-testid="ai-field-cooldown"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldRetryCount')">
                    <n-input-number
                        v-model:value="form.retryCount"
                        :min="0"
                        style="width: 100%"
                        data-testid="ai-field-retry"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldFallbackProvider')">
                    <n-select
                        v-model:value="form.fallbackProvider"
                        :options="providerOptions"
                        clearable
                        data-testid="ai-field-fallback-provider"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldFallbackApiUrl')">
                    <n-input
                        v-model:value="form.fallbackApiUrl"
                        clearable
                        data-testid="ai-field-fallback-apiurl"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldFallbackToken')">
                    <n-input
                        v-model:value="form.fallbackToken"
                        type="password"
                        show-password-on="click"
                        data-testid="ai-field-fallback-token"
                    />
                </n-form-item>

                <n-form-item :label="t('views.aiTemplates.fieldFallbackText')">
                    <n-input
                        v-model:value="form.fallbackText"
                        type="textarea"
                        :rows="2"
                        :placeholder="t('views.aiTemplates.fieldFallbackTextPlaceholder')"
                        data-testid="ai-field-fallback-text"
                    />
                </n-form-item>

                <!-- Inline test connection result -->
                <n-alert
                    v-if="testState !== 'idle'"
                    :type="testAlertType"
                    :title="testAlertTitle"
                    closable
                    @close="resetTest"
                    data-testid="ai-test-result"
                >
                    {{ testMessage }}
                </n-alert>
            </n-form>

            <template #footer>
                <n-space justify="end">
                    <n-button :disabled="store.loading || testing" @click="showModal = false">
                        {{ t('views.aiTemplates.cancel') }}
                    </n-button>
                    <n-button
                        :loading="testing"
                        :disabled="store.loading"
                        @click="handleTestConnection"
                        data-testid="ai-test-connection"
                    >
                        {{ testing ? t('views.aiTemplates.testing') : t('views.aiTemplates.testConnection') }}
                    </n-button>
                    <n-button
                        type="primary"
                        :loading="store.loading"
                        :disabled="store.loading || testing || !form.name.trim()"
                        @click="handleSave"
                        data-testid="ai-save"
                    >
                        {{ t('views.aiTemplates.save') }}
                    </n-button>
                </n-space>
            </template>
        </n-modal>
    </n-card>
</template>

<script setup lang="ts">
import { computed, h, onMounted, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import {
    NAlert,
    NButton,
    NCard,
    NDataTable,
    NForm,
    NFormItem,
    NInput,
    NInputNumber,
    NModal,
    NPopconfirm,
    NSelect,
    NSpace,
    NSwitch,
    NTag,
    useMessage,
} from 'naive-ui';
import type { DataTableColumns, SelectOption } from 'naive-ui';
import axios from 'axios';

import { testAIHealth } from '../api/aiTemplates';
import type { AITemplate, AITemplateForm } from '../api/types';
import { useAITemplatesStore } from '../stores/aiTemplates';

const store = useAITemplatesStore();
const message = useMessage();
const { t } = useI18n();

const normalizeErrorMessage = (e: unknown, fallback: string) => {
    if (e instanceof Error && e.message) return e.message;
    return fallback;
};

const formatUnixLike = (value: number) => {
    if (!value) return '-';
    const ms = value >= 1_000_000_000_000 ? value : value * 1000;
    return new Date(ms).toLocaleString();
};

const providerOptions = computed<SelectOption[]>(() => [
    { label: t('views.aiTemplates.providerOpenAI'), value: 'openai' },
    { label: t('views.aiTemplates.providerQingyunke'), value: 'qingyunke' },
]);

const providerLabel = (provider: string) => {
    if (provider === 'openai') return t('views.aiTemplates.providerOpenAI');
    if (provider === 'qingyunke') return t('views.aiTemplates.providerQingyunke');
    return provider || '-';
};

const emptyForm = (): AITemplateForm => ({
    name: '',
    provider: 'openai',
    apiUrl: '',
    apiToken: '',
    model: '',
    temperature: 1,
    maxTokens: 0,
    prompt: '',
    memoryEnabled: false,
    qpsLimit: 0,
    userCooldownSec: 0,
    retryCount: 0,
    fallbackProvider: '',
    fallbackApiUrl: '',
    fallbackToken: '',
    fallbackText: '',
});

// Modal / form state
const showModal = ref(false);
const editingId = ref<number | null>(null);
const form = reactive<AITemplateForm>(emptyForm());

const modalTitle = computed(() =>
    editingId.value === null
        ? t('views.aiTemplates.newTemplateTitle')
        : t('views.aiTemplates.editTemplateTitle'),
);

const assignForm = (next: AITemplateForm) => {
    Object.assign(form, next);
};

// Test connection state
type TestState = 'idle' | 'success' | 'error';
const testState = ref<TestState>('idle');
const testing = ref(false);
const testMessage = ref('');

const resetTest = () => {
    testState.value = 'idle';
    testMessage.value = '';
};

const testAlertType = computed(() => (testState.value === 'success' ? 'success' : 'error'));
const testAlertTitle = computed(() =>
    testState.value === 'success'
        ? t('views.aiTemplates.testConnection')
        : t('views.aiTemplates.testFailed'),
);

const openCreateModal = () => {
    editingId.value = null;
    assignForm(emptyForm());
    resetTest();
    showModal.value = true;
};

const openEditModal = (row: AITemplate) => {
    editingId.value = row.id;
    assignForm({
        name: row.name,
        provider: row.provider,
        apiUrl: row.apiUrl,
        // Token comes masked; keep masked so we send '****' = "keep existing".
        apiToken: row.apiToken,
        model: row.model,
        temperature: row.temperature,
        maxTokens: row.maxTokens,
        prompt: row.prompt,
        memoryEnabled: row.memoryEnabled,
        qpsLimit: row.qpsLimit,
        userCooldownSec: row.userCooldownSec,
        retryCount: row.retryCount,
        fallbackProvider: row.fallbackProvider,
        fallbackApiUrl: row.fallbackApiUrl,
        fallbackToken: row.fallbackToken,
        fallbackText: row.fallbackText,
    });
    resetTest();
    showModal.value = true;
};

const buildPayload = (): AITemplateForm => ({ ...form });

const handleSave = async () => {
    if (!form.name.trim()) {
        message.warning(t('views.aiTemplates.nameRequired'));
        return;
    }
    if (!form.provider) {
        message.warning(t('views.aiTemplates.providerRequired'));
        return;
    }

    const payload = buildPayload();

    try {
        if (editingId.value === null) {
            await store.create(payload);
            message.success(t('views.aiTemplates.createSuccess'));
        } else {
            await store.update(editingId.value, payload);
            message.success(t('views.aiTemplates.updateSuccess'));
        }
        showModal.value = false;
    } catch (e) {
        const fallback =
            editingId.value === null
                ? t('views.aiTemplates.createFailed')
                : t('views.aiTemplates.updateFailed');
        message.error(normalizeErrorMessage(e, fallback));
    }
};

const handleTestConnection = async () => {
    testing.value = true;
    resetTest();
    try {
        const res = await testAIHealth({
            provider: form.provider,
            apiUrl: form.apiUrl,
            apiToken: form.apiToken,
            model: form.model,
        });
        if (!res.code || !res.data) {
            testState.value = 'error';
            testMessage.value = res.msg || t('views.aiTemplates.testFailed');
            return;
        }
        testState.value = 'success';
        testMessage.value = t('views.aiTemplates.testSuccess', { ms: res.data.latencyMs });
    } catch (e) {
        testState.value = 'error';
        testMessage.value = normalizeErrorMessage(e, t('views.aiTemplates.testFailed'));
    } finally {
        testing.value = false;
    }
};

const handleDelete = async (row: AITemplate) => {
    try {
        await store.remove(row.id);
        message.success(t('views.aiTemplates.deleted'));
    } catch (e) {
        if (axios.isAxiosError(e) && e.response?.status === 409) {
            message.error(t('views.aiTemplates.inUse'));
            return;
        }
        message.error(normalizeErrorMessage(e, t('views.aiTemplates.deleteFailed')));
    }
};

const handleRefresh = async () => {
    try {
        await store.fetch();
    } catch (e) {
        message.error(normalizeErrorMessage(e, t('views.aiTemplates.fetchFailed')));
    }
};

const columns: DataTableColumns<AITemplate> = [
    {
        title: () => t('views.aiTemplates.colName'),
        key: 'name',
        width: 160,
        ellipsis: { tooltip: true },
    },
    {
        title: () => t('views.aiTemplates.colProvider'),
        key: 'provider',
        width: 130,
        render(row) {
            return providerLabel(row.provider);
        },
    },
    {
        title: () => t('views.aiTemplates.colModel'),
        key: 'model',
        width: 150,
        ellipsis: { tooltip: true },
        render(row) {
            return row.model || '-';
        },
    },
    {
        title: () => t('views.aiTemplates.colMemory'),
        key: 'memoryEnabled',
        width: 90,
        render(row) {
            return h(
                NTag,
                { type: row.memoryEnabled ? 'success' : 'default', size: 'small', bordered: false },
                { default: () => (row.memoryEnabled ? t('views.aiTemplates.yes') : t('views.aiTemplates.no')) },
            );
        },
    },
    {
        title: () => t('views.aiTemplates.colQpsLimit'),
        key: 'qpsLimit',
        width: 100,
        render(row) {
            return row.qpsLimit || '-';
        },
    },
    {
        title: () => t('views.aiTemplates.colFallback'),
        key: 'fallbackProvider',
        width: 130,
        render(row) {
            return row.fallbackProvider ? providerLabel(row.fallbackProvider) : '-';
        },
    },
    {
        title: () => t('views.aiTemplates.colCreated'),
        key: 'createdAt',
        width: 190,
        render(row) {
            return formatUnixLike(row.createdAt);
        },
    },
    {
        title: () => t('views.aiTemplates.colActions'),
        key: 'actions',
        width: 170,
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
                                onClick: () => openEditModal(row),
                                'data-testid': 'ai-edit-' + row.id,
                            },
                            { default: () => t('views.aiTemplates.edit') },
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
                                        {
                                            size: 'small',
                                            type: 'error',
                                            disabled: store.loading,
                                            'data-testid': 'ai-delete-' + row.id,
                                        },
                                        { default: () => t('views.aiTemplates.delete') },
                                    ),
                                default: () => t('views.aiTemplates.confirmDelete'),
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
        message.error(normalizeErrorMessage(e, t('views.aiTemplates.fetchFailed')));
    }
});
</script>
