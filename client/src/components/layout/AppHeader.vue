<template>
  <v-app-bar flat border="b" :height="width < 768 && $slots.search ? 112 : 64">
    <div class="header-inner">
      <div class="brand-group">
        <v-btn
          v-if="showDrawerToggle"
          icon
          variant="text"
          size="36"
          rounded="sm"
          aria-label="メニューを開く"
          class="menu-toggle"
          @click="emit('toggle-drawer')"
        >
          <v-icon :icon="mdiMenu" size="22" />
        </v-btn>

        <RouterLink to="/" class="brand">
          <v-avatar color="subtle" rounded="md" border size="34" aria-hidden="true">
            <v-icon :icon="mdiChatOutline" size="18" class="on-surface" />
          </v-avatar>
          <span class="brand-name">traP知恵袋</span>
        </RouterLink>
      </div>

      <div v-if="$slots.search" class="search-field"><slot name="search" /></div>

      <div class="header-actions">
        <QuestionCreateDialog />
        <UserMenu />
      </div>
    </div>
  </v-app-bar>
</template>

<script setup lang="ts">
import { mdiChatOutline, mdiMenu } from "@mdi/js";
import { RouterLink } from "vue-router";
import { useDisplay } from "vuetify";

import QuestionCreateDialog from "@/components/question/create/QuestionCreateDialog.vue";
import UserMenu from "@/components/user/UserMenu.vue";

defineProps<{ showDrawerToggle?: boolean }>();
const emit = defineEmits<{ "toggle-drawer": [] }>();

const { width } = useDisplay();
</script>

<style scoped>
.header-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  width: 100%;
  max-width: 1440px;
  margin-inline: auto;
  padding: 0 40px;
}

.brand-group {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.menu-toggle {
  color: var(--text-secondary);
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  color: var(--text);
  text-decoration: none;
}

.brand-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 18px;
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.01em;
}

.search-field {
  flex: 1;
  min-width: 0;
  max-width: 480px;
}

.header-actions {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 14px;
}

@media (max-width: 959.98px) {
  .header-inner {
    gap: 12px;
    padding: 0 16px;
  }
}

@media (max-width: 767.98px) {
  .header-inner {
    flex-wrap: wrap;
    gap: 10px 8px;
    padding: 0 12px;
  }

  .brand {
    gap: 8px;
  }

  .brand-name {
    font-size: 16px;
  }

  .search-field {
    order: 3;
    flex: 1 0 100%;
    max-width: none;
  }

  .header-actions {
    gap: 8px;
  }
}
</style>
