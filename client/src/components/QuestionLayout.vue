<template>
  <AppHeader>
    <template #search><SearchField :tag="tag" /></template>
  </AppHeader>
  <v-main tag="div">
    <div class="layout" :class="{ detail }">
      <HomeSidebar :category="category" :tag="tag" :unanswered-count="unansweredCount" />
      <main class="main">
        <slot />
      </main>
    </div>
  </v-main>
</template>

<script setup lang="ts">
import type { Category } from "../types/question";
import AppHeader from "./AppHeader.vue";
import HomeSidebar from "./HomeSidebar.vue";
import SearchField from "./SearchField.vue";

defineProps<{
  detail?: boolean;
  tag?: string;
  category?: Category;
  unansweredCount: number | null;
}>();
</script>

<style scoped>
.layout {
  display: grid;
  align-items: start;
  grid-template-columns: 240px minmax(0, 1fr);
  gap: 24px;
  max-width: 1440px;
  margin: 0 auto;
  padding: 24px 24px 32px;
}

.main {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 100%;
  min-width: 0;
  max-width: 880px;
  margin: 0 auto;
}

@media (min-width: 960px) {
  .layout.detail {
    padding-bottom: 12px;
  }
}

.detail .main {
  gap: 20px;
}

@media (max-width: 959.98px) {
  .detail .main {
    grid-row: 1;
  }

  .layout {
    grid-template-columns: minmax(0, 1fr);
    padding: 16px;
  }
}
</style>
