import { computed } from "vue";

import { useSettings } from "@/composables/useSettings";

export interface DonateConfig {
    yoomoneyUrl: string;
    cloudtipUrl: string;
}

export function useDonate() {
    const settings = useSettings();

    const config = computed<DonateConfig>(() => ({
        yoomoneyUrl: settings.value.yoomoneyUrl,
        cloudtipUrl: settings.value.cloudtipUrl,
    }));

    return {
        config,
    };
}
