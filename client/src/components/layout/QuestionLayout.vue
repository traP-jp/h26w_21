<template>
  <AppHeader :show-drawer-toggle="isDrawerMode" @toggle-drawer="drawerOpen = !drawerOpen">
    <template #search><SearchField /></template>
  </AppHeader>

  <v-navigation-drawer
    v-if="isDrawerMode"
    v-model="drawerOpen"
    temporary
    width="280"
    aria-label="サイドメニュー"
  >
    <div class="drawer-header">
      <div class="drawer-brand">
        <v-avatar color="subtle" rounded="md" border size="30" aria-hidden="true">
          <v-icon :icon="mdiChatOutline" size="16" class="on-surface" />
        </v-avatar>
        <span class="drawer-brand-name">traP知恵袋</span>
      </div>
      <v-btn
        icon
        variant="text"
        size="28"
        rounded="sm"
        aria-label="メニューを閉じる"
        class="drawer-close"
        @click="drawerOpen = false"
      >
        <v-icon :icon="mdiClose" size="18" />
      </v-btn>
    </div>
    <HomeSidebar :category="category" :tag="tag" :author="author" @navigate="drawerOpen = false" />
  </v-navigation-drawer>

  <v-main tag="div">
    <div class="layout" :class="{ detail, compact: isDrawerMode }">
      <HomeSidebar
        v-if="!isDrawerMode"
        v-sidebar-scroll
        class="desktop-sidebar"
        :category="category"
        :tag="tag"
        :author="author"
      />
      <main class="main">
        <slot />
      </main>
    </div>
  </v-main>
</template>

<script lang="ts">
// 一覧と詳細でレイアウトが作り直されても、サイドバーの位置を引き継ぐ。
let sidebarScrollTop = 0;
</script>

<script setup lang="ts">
import { mdiChatOutline, mdiClose } from "@mdi/js";
import { computed, nextTick, ref, watch, type ObjectDirective } from "vue";
import { useRoute } from "vue-router";
import { useDisplay } from "vuetify";

import SearchField from "@/components/search/SearchField.vue";
import type { Category } from "@/types/question";

import AppHeader from "./AppHeader.vue";
import HomeSidebar from "./HomeSidebar.vue";

defineProps<{
  detail?: boolean;
  tag?: string;
  category?: Category;
  author?: string;
}>();

const { width } = useDisplay();
const isDrawerMode = computed(() => width.value < 960);
const vSidebarScroll: ObjectDirective<HTMLElement> = {
  async mounted(element) {
    // AppHeader の高さがレイアウトに反映されてから復元する。
    await nextTick();
    element.scrollTop = sidebarScrollTop;
  },
  beforeUnmount(element) {
    sidebarScrollTop = element.scrollTop;
  },
};

const drawerOpen = ref(false);
const route = useRoute();

watch([isDrawerMode, () => route.fullPath], () => {
  drawerOpen.value = false;
});
</script>

<style scoped>
.drawer-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 12px 14px 16px;
  border-bottom: 1px solid var(--border);
}

.drawer-brand {
  display: flex;
  align-items: center;
  gap: 8px;
}

.drawer-brand-name {
  font-size: 16px;
  font-weight: 700;
  line-height: 20px;
}

.drawer-close {
  color: var(--text-muted);
}

.layout {
  display: grid;
  align-items: start;
  grid-template-columns: 240px minmax(0, 1fr);
  gap: 24px;
  max-width: 1440px;
  margin: 0 auto;
  padding: 24px 24px 0;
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

.layout.compact {
  grid-template-columns: minmax(0, 1fr);
  padding: 16px;
}

@media (min-width: 960px) {
  .desktop-sidebar {
    position: sticky;
    top: calc(var(--v-layout-top) + 24px);
    max-height: calc(100dvh - var(--v-layout-top) - 24px);
    overflow-y: auto;
    overscroll-behavior-y: contain;
  }

  .main {
    padding-bottom: 32px;
  }

  .detail .main {
    padding-bottom: 12px;
  }
}

.detail .main {
  gap: 20px;
}
</style>
