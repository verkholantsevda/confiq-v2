<template>
    <Dialog
        :visible="visible"
        modal
        :header="t('dialog.configtypes.delete')"
        :style="{ width: '30rem' }"
        @update:visible="emit('update:visible', $event)"
    >
        <div class="content">
            <i class="pi pi-exclamation-triangle warning-icon" />

            <div class="message">
                <p>
                    {{ t("dialog.configtypes.delete_confirm", { name: configType?.name ?? "" }) }}
                </p>

                <small>
                    {{ t("dialog.configtypes.cant_message_delete") }}
                </small>
            </div>
        </div>

        <p v-if="error" class="error">
            {{ error }}
        </p>

        <template #footer>
            <Button
                :label="t('common.cancel')"
                severity="secondary"
                outlined
                @click="emit('update:visible', false)"
            />

            <Button
                :label="t('common.delete')"
                icon="pi pi-trash"
                severity="danger"
                :loading="loading"
                @click="remove"
            />
        </template>
    </Dialog>
</template>

<script setup lang="ts">
import { ref } from "vue";
import axios from "axios";
import { useI18n } from "vue-i18n";

import Dialog from "primevue/dialog";
import Button from "primevue/button";

import { deleteConfigType } from "@/api/configTypes";
import type { ConfigType } from "@/types/configType";

const { t } = useI18n();

const props = defineProps<{
    visible: boolean;
    configType: ConfigType | null;
}>();

const emit = defineEmits<{
    (e: "update:visible", value: boolean): void;
    (e: "deleted"): void;
}>();

const loading = ref(false);
const error = ref("");

async function remove() {
    if (!props.configType) return;

    loading.value = true;
    error.value = "";

    try {
        await deleteConfigType(props.configType.id);

        emit("deleted");
        emit("update:visible", false);
    } catch (e) {
        error.value =
            axios.isAxiosError(e) && e.response?.status === 409
                ? t("dialog.configtypes.delete_has_configs")
                : t("common.actionFailed");
    } finally {
        loading.value = false;
    }
}
</script>

<style scoped>
.content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 1rem;
    text-align: center;
    padding: .5rem 0;
}

.message {
    display: flex;
    flex-direction: column;
    gap: .35rem;
}

.message p {
    margin: 0;
}

.message small {
    color: var(--text-color-secondary);
}

.error {
    margin: 1rem 0 0;
    color: var(--p-red-500);
    text-align: center;
}

.warning-icon {
    font-size: 2.5rem;
    color: var(--p-red-500);
}
</style>
