<template>
  <v-app-bar flat :height="width < 768 && $slots.search ? 112 : 64">
    <div class="header-inner">
      <div class="brand-group">
        <v-btn
          v-if="showDrawerToggle"
          icon
          variant="text"
          size="36"
          rounded="sm"
          :aria-label="drawerOpen ? 'メニューを閉じる' : 'メニューを開く'"
          :aria-expanded="drawerOpen"
          class="menu-toggle"
          @click="emit('toggle-drawer')"
        >
          <v-icon :icon="mdiMenu" size="22" />
        </v-btn>

        <RouterLink to="/" class="brand">
          <AppLogo />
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
import { mdiMenu } from "@mdi/js";
import { RouterLink } from "vue-router";
import { useDisplay } from "vuetify";

import QuestionCreateDialog from "@/components/question/create/QuestionCreateDialog.vue";
import UserMenu from "@/components/user/UserMenu.vue";

import AppLogo from "./AppLogo.vue";

defineProps<{ showDrawerToggle?: boolean; drawerOpen?: boolean }>();
const emit = defineEmits<{ "toggle-drawer": [] }>();

const { width } = useDisplay();
</script>

<style scoped>
.header-inner {
  display: grid;
  grid-template-columns: 1fr minmax(250px, 480px) 1fr;
  align-items: center;
  gap: 16px;
  width: 100%;
  max-width: 1470px;
  margin-inline: auto;
  padding: 0 54px;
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
  flex-shrink: 0;
}

.search-field {
  grid-column: 2;
  min-width: 0;
}

.header-actions {
  display: flex;
  grid-column: 3;
  flex-shrink: 0;
  align-items: center;
  justify-content: flex-end;
  gap: 16px;
}

@media (max-width: 959.98px) {
  .header-inner {
    gap: 12px;
    padding: 0 16px;
  }
}

@media (max-width: 767.98px) {
  .header-inner {
    grid-template-columns: 1fr auto;
    gap: 8px;
    padding: 0 12px;
  }

  .search-field {
    grid-column: 1 / -1;
    grid-row: 2;
  }

  .header-actions {
    grid-column: 2;
    gap: 8px;
  }
}
</style>
