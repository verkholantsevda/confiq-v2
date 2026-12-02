import { defineStore } from "pinia";

export const useDialogsStore = defineStore("dialogs", {
  state: () => ({
    userCreate: false,
    endpointCreate: false,
    groupCreate: false,
    configCreate: false,
    createdUserCredentials: null as { username: string; password: string } | null,
  }),

  actions: {
    setCreatedUserCredentials(credentials: { username: string; password: string }) {
      this.createdUserCredentials = credentials;
    },
    clearCreatedUserCredentials() {
      this.createdUserCredentials = null;
    },
    openUserCreate() {
      this.userCreate = true;
    },
    openEndpointCreate() {
      this.endpointCreate = true;
    },
    openGroupCreate() {
      this.groupCreate = true;
    },
    openConfigCreate() {
      this.configCreate = true;
    },
  },
});
