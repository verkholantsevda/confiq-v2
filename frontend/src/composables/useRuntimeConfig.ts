import { ref } from 'vue';

export interface RuntimeConfig {
    appUrl: string;
    appVersion: string;
    passwordMinLength: number;
}

const runtimeConfig = ref<RuntimeConfig>({
    appUrl: '',
    appVersion: '0.1.1',
    passwordMinLength: 10,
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
                const minLength = Number(config.passwordMinLength);

                runtimeConfig.value = {
                    appUrl: config.appUrl ?? '',
                    appVersion: config.appVersion || '0.1.1',
                    passwordMinLength: Number.isInteger(minLength) && minLength >= 1 && minLength <= 72
                        ? minLength
                        : 10,
                };
            })
            .catch(() => undefined);
    }

    return loadPromise;
}
