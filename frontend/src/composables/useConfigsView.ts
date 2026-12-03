// src/composables/useConfigsView.ts

import { computed } from "vue";

import { useConfigurations } from "@/composables/useConfigs";
import { useAuthStore } from "@/stores/auth";

export function useConfigsView() {
    const configurationsStore = useConfigurations();
    const auth = useAuthStore();
    
    async function load() {
        await configurationsStore.loadConfigurations();
    }

    const configs = computed(() => configurationsStore.configurations.value);

    const totalConfigs = computed(() => configs.value.length);

    const usedConfigs = computed(() => configs.value.length);

    const configLimit = computed(() => auth.user?.config_limit ?? 5);

    const availableConfigs = computed(
        () => Math.max(0, configLimit.value - usedConfigs.value),
    );

    const loading = computed(() => configurationsStore.loading.value);

    return {
        configs,
        loading,
        totalConfigs,
        usedConfigs,
        configLimit,
        availableConfigs,
        load,
    };
}
