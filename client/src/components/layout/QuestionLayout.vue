<template>
  <AppHeader
    :show-drawer-toggle="isDrawerMode"
    :drawer-open="drawerOpen"
    @toggle-drawer="drawerOpen = !drawerOpen"
  >
    <template #search><SearchField /></template>
  </AppHeader>

  <v-navigation-drawer
    v-if="isDrawerMode"
    v-model="drawerOpen"
    temporary
    width="280"
    aria-label="サイドメニュー"
  >
    <HomeSidebar
      :category="category"
      :tags="tags"
      :author="author"
      @navigate="drawerOpen = false"
    />
  </v-navigation-drawer>

  <v-main tag="div">
    <div class="layout" :class="{ detail, compact: isDrawerMode }">
      <div v-if="!isDrawerMode" class="sidebar-column">
        <HomeSidebar
          v-sidebar-scroll
          class="desktop-sidebar"
          :category="category"
          :tags="tags"
          :author="author"
        />
      </div>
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
import { computed, nextTick, ref, watch, type ObjectDirective } from "vue";
import { useRoute } from "vue-router";
import { useDisplay } from "vuetify";

import SearchField from "@/components/search/SearchField.vue";
import type { Category } from "@/types/question";

import AppHeader from "./AppHeader.vue";
import HomeSidebar from "./HomeSidebar.vue";

defineProps<{
  detail?: boolean;
  tags?: string[];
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
.layout {
  --layout-padding-top: 40px;
  --sidebar-width: 240px;

  display: grid;
  align-items: start;
  grid-template-columns: var(--sidebar-width) minmax(0, 880px);
  justify-content: center;
  column-gap: 64px;
  width: calc(100% - 32px);
  margin: 0 auto;
  padding-top: var(--layout-padding-top);
}

.main {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 100%;
  min-width: 0;
}

.layout.compact {
  grid-template-columns: minmax(0, 1fr);
  padding-top: 20px;
}

@media (min-width: 960px) {
  /* ヘッダーと同じく画面に固定し、ページのバウンスでも本文だけが動くようにする。
     横位置は left を指定せず、.sidebar-column の位置をそのまま使う。
     サイドバー自身の上の余白は消して、中身を本文の上端にそろえる。 */
  .layout .desktop-sidebar {
    position: fixed;
    top: calc(var(--v-layout-top) + var(--layout-padding-top));
    width: var(--sidebar-width);
    max-height: calc(100dvh - var(--v-layout-top) - var(--layout-padding-top));
    padding-top: 0;
    overflow-y: auto;
    overscroll-behavior-y: contain;
  }

  .main {
    padding-bottom: 48px;
  }

  .detail .main {
    padding-bottom: 12px;
  }
}

.detail .main {
  gap: 20px;
}
</style>
