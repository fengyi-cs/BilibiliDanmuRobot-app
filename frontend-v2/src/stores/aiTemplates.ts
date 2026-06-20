import { defineStore } from 'pinia';
import { ref, type Ref } from 'vue';

import {
    createAITemplate,
    deleteAITemplate,
    listAITemplates,
    updateAITemplate,
} from '../api/aiTemplates';
import type { AITemplate, AITemplateForm } from '../api/types';

export const useAITemplatesStore = defineStore('aiTemplates', () => {
    const items: Ref<AITemplate[]> = ref([]);
    const loading: Ref<boolean> = ref(false);

    const refreshList = async () => {
        const res = await listAITemplates();
        if (!res.code) {
            throw new Error(res.msg || 'Failed to fetch AI templates');
        }
        items.value = res.data ?? [];
    };

    const fetch = async () => {
        loading.value = true;
        try {
            await refreshList();
        } finally {
            loading.value = false;
        }
    };

    const create = async (form: AITemplateForm) => {
        loading.value = true;
        try {
            const res = await createAITemplate(form);
            if (!res.code) {
                throw new Error(res.msg || 'Failed to create AI template');
            }
            await refreshList();
        } finally {
            loading.value = false;
        }
    };

    const update = async (id: number, form: AITemplateForm) => {
        loading.value = true;
        try {
            const res = await updateAITemplate(id, form);
            if (!res.code) {
                throw new Error(res.msg || 'Failed to update AI template');
            }
            await refreshList();
        } finally {
            loading.value = false;
        }
    };

    const remove = async (id: number) => {
        loading.value = true;
        try {
            const res = await deleteAITemplate(id);
            if (!res.code) {
                throw new Error(res.msg || 'Failed to delete AI template');
            }
            await refreshList();
        } finally {
            loading.value = false;
        }
    };

    return {
        items,
        loading,
        fetch,
        create,
        update,
        remove,
    };
});
