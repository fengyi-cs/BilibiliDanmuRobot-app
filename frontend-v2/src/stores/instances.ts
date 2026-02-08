import { defineStore } from 'pinia';
import { ref } from 'vue';
import { getInstances, type InstanceStatus } from '../api/instances';

export const useInstancesStore = defineStore('instances', () => {
    const instances = ref<InstanceStatus[]>([]);
    const loading = ref(false);
    const polling = ref(false);
    let timer: number | null = null;

    const fetchInstances = async (silent = false) => {
        if (!silent) loading.value = true;
        try {
            const res = await getInstances();
            if (res.code && res.data) {
                instances.value = res.data;
            }
        } catch (error) {
            console.error('Failed to fetch instances:', error);
        } finally {
            if (!silent) loading.value = false;
        }
    };

    const startPolling = () => {
        if (timer) return;
        polling.value = true;
        fetchInstances(false);
        timer = window.setInterval(() => {
            fetchInstances(true);
        }, 3000);
    };

    const stopPolling = () => {
        if (timer) {
            clearInterval(timer);
            timer = null;
        }
        polling.value = false;
    };

    return {
        instances,
        loading,
        polling,
        fetchInstances,
        startPolling,
        stopPolling
    };
});
