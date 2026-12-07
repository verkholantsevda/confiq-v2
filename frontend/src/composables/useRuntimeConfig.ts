import { ref } from 'vue';

export interface RuntimeConfig {
    appUrl: string;
    appVersion: string;
}

const runtimeConfig = ref<RuntimeConfig>({
    appUrl: '',
    appVersion: '0.1.3',
});

let loadPromise: Promise<void> | null = null;

export function useRuntimeConfig() {
    return runtimeConfig;
}

export function loadRuntimeConfig() {
    if (!loadPromise) {
        loadPromise = fetch('/config.json', { cache: 'no-store' })
            .then(async (response) => {
                if (!response.ok) return;

                const config = await response.json() as Partial<RuntimeConfig>;

                runtimeConfig.value = {
                    appUrl: config.appUrl ?? '',
                    appVersion: config.appVersion || '0.1.3',
                };
            })
            .catch(() => undefined);
    }

    return loadPromise;
}
