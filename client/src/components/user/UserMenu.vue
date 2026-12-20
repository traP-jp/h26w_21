<template>
  <v-menu location="bottom end" :offset="8">
    <template #activator="{ props: menuProps }">
      <button
        v-bind="menuProps"
        type="button"
        class="avatar-button"
        aria-label="ユーザーメニューを開く"
      >
        <UserIcon
          v-if="me"
          :traq-id="me.traqId"
          :size="36"
          color="primary-soft"
          class="user-avatar"
        />
        <v-avatar v-else size="36" color="primary-soft" class="user-avatar" />
      </button>
    </template>

    <v-card class="user-menu-card" border elevation="6">
      <div class="profile-header">
        <UserIcon
          v-if="me"
          :traq-id="me.traqId"
          :size="32"
          color="primary-soft"
          class="user-avatar"
        />
        <v-avatar v-else size="32" color="primary-soft" class="user-avatar" />
        <div class="profile-names">
          <p class="display-name">{{ me?.displayName ?? "読み込み中…" }}</p>
          <p v-if="me" class="traq-id">@{{ me.traqId }}</p>
        </div>
      </div>

      <v-divider class="my-1" />

      <v-list density="compact" class="pa-1" bg-color="transparent">
        <v-list-item
          :to="{ name: 'profile' }"
          :active="false"
          :prepend-icon="mdiAccountCircleOutline"
        >
          <v-list-item-title class="menu-label">プロフィール</v-list-item-title>
        </v-list-item>
        <v-list-item
          v-if="me"
          :to="questionAuthorLocation(me.traqId)"
          :active="false"
          :prepend-icon="mdiForumOutline"
        >
          <v-list-item-title class="menu-label">自分の質問</v-list-item-title>
        </v-list-item>
        <v-list-item :disabled="!me" :prepend-icon="mdiPencilOutline" @click="renameOpen = true">
          <v-list-item-title class="menu-label">表示名を変更</v-list-item-title>
        </v-list-item>
      </v-list>
    </v-card>
  </v-menu>

  <DisplayNameDialog v-model="renameOpen" />
</template>

<script setup lang="ts">
import { mdiAccountCircleOutline, mdiForumOutline, mdiPencilOutline } from "@mdi/js";
import { onMounted, ref } from "vue";

import { useMe } from "@/composables/useMe";
import { questionAuthorLocation } from "@/lib/questionRoutes";

import DisplayNameDialog from "./DisplayNameDialog.vue";
import UserIcon from "./UserIcon.vue";

const { me, loadMe } = useMe();
const renameOpen = ref(false);

onMounted(() => {
  void loadMe();
});
</script>

<style scoped>
.avatar-button {
  display: inline-flex;
  padding: 0;
  border: 0;
  border-radius: 9999px;
  background: transparent;
  cursor: pointer;
}

.avatar-button:focus-visible {
  outline: 2px solid var(--primary);
  outline-offset: 2px;
}

.user-avatar {
  font-size: 14px;
  font-weight: 700;
  color: var(--primary-text);
  user-select: none;
}

.user-menu-card {
  width: 236px;
  padding: 4px;
  border-color: var(--border);
}

.profile-header {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
}

.profile-names {
  min-width: 0;
}

.display-name {
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  font-weight: 700;
  line-height: 18px;
}

.traq-id {
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
  font-weight: 500;
  line-height: 16px;
  color: var(--text-muted);
}

.menu-label {
  font-size: 13px;
  font-weight: 500;
}
</style>
