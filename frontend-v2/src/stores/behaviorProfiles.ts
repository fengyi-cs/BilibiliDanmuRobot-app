import { defineStore } from 'pinia';
import { ref, type Ref } from 'vue';

import {
    createBehaviorProfile,
    deleteBehaviorProfile,
    listBehaviorProfiles,
    updateBehaviorProfile,
} from '../api/behaviorProfiles';
import type { BehaviorProfile, BehaviorProfileForm } from '../api/types';

export const useBehaviorProfilesStore = defineStore('behaviorProfiles', () => {
    const items: Ref<BehaviorProfile[]> = ref([]);
    const loading: Ref<boolean> = ref(false);

    const refreshList = async () => {
        const res = await listBehaviorProfiles();
        if (!res.code) {
            throw new Error(res.msg || 'Failed to fetch behavior profiles');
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

    const create = async (form: BehaviorProfileForm) => {
        loading.value = true;
        try {
            const res = await createBehaviorProfile(form);
            if (!res.code) {
                throw new Error(res.msg || 'Failed to create behavior profile');
            }
            await refreshList();
        } finally {
            loading.value = false;
        }
    };

    const update = async (id: number, form: BehaviorProfileForm) => {
        loading.value = true;
        try {
            const res = await updateBehaviorProfile(id, form);
            if (!res.code) {
                throw new Error(res.msg || 'Failed to update behavior profile');
            }
            await refreshList();
        } finally {
            loading.value = false;
        }
    };

    const remove = async (id: number) => {
        loading.value = true;
        try {
            const res = await deleteBehaviorProfile(id);
            if (!res.code) {
                throw new Error(res.msg || 'Failed to delete behavior profile');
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
