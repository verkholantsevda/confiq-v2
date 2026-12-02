<template>
    <section class="credentials-banner" aria-live="polite">
        <div class="credentials-banner__content">
            <strong>{{ t('pages.users.credentials_title') }}</strong>
            <span>{{ t('pages.users.credentials_url') }}: {{ appUrl }}</span>
            <span>{{ t('pages.users.username') }}: {{ credentials.username }}</span>
            <span>{{ t('dialog.users.password.value') }}: {{ credentials.password }}</span>
        </div>
        <Button
            :label="copied ? t('pages.users.credentials_copied') : t('pages.users.copy_credentials')"
            icon="pi pi-copy"
            @click="copyCredentials"
        />
        <Button
            icon="pi pi-times"
            text
            rounded
            :aria-label="t('common.close')"
            :title="t('common.close')"
            @click="emit('close')"
        />
    </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import Button from 'primevue/button';

const props = defineProps<{
    credentials: { username: string; password: string };
}>();

const emit = defineEmits<{ (event: 'close'): void }>();
const { t } = useI18n({ useScope: 'global' });
const appUrl = ref(window.location.origin);
const copied = ref(false);

onMounted(() => {
    void fetch('/config.json', { cache: 'no-store' })
        .then((response) => response.ok ? response.json() as Promise<{ appUrl?: string }> : null)
        .then((config) => {
            if (config?.appUrl) appUrl.value = config.appUrl.replace(/\/$/, '');
        })
        .catch(() => undefined);
});

async function copyCredentials() {
    const message = [
        `🔐 ${t('pages.users.credentials_title')}`,
        `🌐 ${t('pages.users.credentials_url')}: ${appUrl.value}`,
        `👤 ${t('pages.users.username')}: ${props.credentials.username}`,
        `🔑 ${t('dialog.users.password.value')}: ${props.credentials.password}`,
    ].join('\n');

    await navigator.clipboard.writeText(message);
    copied.value = true;
}
</script>

<style scoped>
.credentials-banner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    margin: 1rem 0;
    padding: 1rem;
    border: 1px solid var(--p-primary-color);
    border-radius: var(--p-border-radius);
    background: var(--p-surface-card);
    color: var(--p-text-color);
}

.credentials-banner__content {
    display: flex;
    flex-direction: column;
    gap: .35rem;
    overflow-wrap: anywhere;
}

@media (max-width: 600px) {
    .credentials-banner {
        align-items: stretch;
        flex-direction: column;
    }
}
</style>
