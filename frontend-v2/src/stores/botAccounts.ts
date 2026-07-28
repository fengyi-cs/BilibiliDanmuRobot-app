import { defineStore } from 'pinia';
import { ref, type Ref } from 'vue';

import { createBotAccount, deleteBotAccount, listBotAccounts } from '../api/botAccounts';
import type { BotAccount } from '../api/types';

export const useBotAccountsStore = defineStore('botAccounts', () => {
    const items: Ref<BotAccount[]> = ref([]);
    const loading: Ref<boolean> = ref(false);

    const refreshList = async () => {
        const res = await listBotAccounts();
        if (!res.code) {
            throw new Error(res.msg || 'Failed to fetch bot accounts');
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

    const create = async (alias: string) => {
        loading.value = true;
        try {
            const res = await createBotAccount({ alias });
            if (!res.code) {
                throw new Error(res.msg || 'Failed to create bot account');
            }
            await refreshList();
            if (!res.data) {
                throw new Error('Bot account was created but the response was empty');
            }
            return res.data;
        } finally {
            loading.value = false;
        }
    };

    const remove = async (id: string) => {
        loading.value = true;
        try {
            const res = await deleteBotAccount(id);
            if (!res.code) {
                throw new Error(res.msg || 'Failed to delete bot account');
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
        remove,
    };
});
