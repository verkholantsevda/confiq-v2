import { ref } from "vue";

import api from "@/api/client";

export interface AppSettings {
    passwordMinLength: number;
    yoomoneyUrl: string;
    cloudtipUrl: string;
}

const defaults: AppSettings = {
    passwordMinLength: 10,
    yoomoneyUrl: "#",
    cloudtipUrl: "#",
};

const settings = ref<AppSettings>({ ...defaults });

let loadPromise: Promise<void> | null = null;

function normalizeMinLength(value: unknown) {
    const minLength = Number(value);

    return Number.isInteger(minLength) && minLength >= 1 && minLength <= 72
        ? minLength
        : defaults.passwordMinLength;
}

function normalizeUrl(value: unknown) {
    return typeof value === "string" && value ? value : null;
}

export function useSettings() {
    return settings;
}

export function loadSettings() {
    if (!loadPromise) {
        loadPromise = api
            .get("/settings")
            .then(({ data }) => {
                settings.value = {
                    passwordMinLength: normalizeMinLength(data?.password_min_length),
                    yoomoneyUrl: normalizeUrl(data?.yoomoney_url) ?? defaults.yoomoneyUrl,
                    cloudtipUrl: normalizeUrl(data?.cloudtip_url) ?? defaults.cloudtipUrl,
                };
            })
            .catch(() => {
                loadPromise = null;
            });
    }

    return loadPromise;
}

export function resetSettings() {
    settings.value = { ...defaults };
    loadPromise = null;
}
