<template>
  <aside class="sidebar">
    <nav aria-label="メインメニュー">
      <ul class="nav-list">
        <li v-for="item in navItems" :key="item.key">
          <v-list-item
            :to="item.to"
            nav
            :prepend-gap="10"
            :active="item.active"
            :aria-current="item.active ? 'page' : undefined"
            color="primary"
            class="nav-item"
          >
            <template #prepend>
              <v-icon :icon="item.icon" size="18" />
            </template>
            <v-list-item-title class="nav-title">{{ item.label }}</v-list-item-title>
            <template v-if="item.badge !== undefined" #append>
              <v-chip
                size="x-small"
                border
                :color="item.active ? 'primary' : 'subtle'"
                variant="flat"
                class="count-chip"
              >
                {{ item.badge }}
              </v-chip>
            </template>
          </v-list-item>
        </li>
      </ul>
    </nav>

    <v-divider class="my-4" />

    <div>
      <p id="sidebar-category-heading" class="section-title">カテゴリ</p>
      <v-list
        density="compact"
        :prepend-gap="10"
        bg-color="transparent"
        aria-labelledby="sidebar-category-heading"
        class="categories pa-0"
      >
        <v-list-item
          v-for="item in categoryItems"
          :key="item.value ?? 'all'"
          :active="route.name === 'home' && category === item.value"
          :aria-current="route.name === 'home' && category === item.value ? 'true' : undefined"
          class="category-item"
          :to="questionCategoryLocation(item.value, homeQuery)"
          :replace="route.name === 'home'"
        >
          <template #prepend>
            <span class="category-dot" aria-hidden="true" />
          </template>
          <v-list-item-title class="category-label">{{ item.label }}</v-list-item-title>
        </v-list-item>
      </v-list>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { mdiHelpCircleOutline, mdiHomeOutline, mdiTrophyOutline } from "@mdi/js";
import { computed } from "vue";
import { useRoute } from "vue-router";

import { QUESTION_CATEGORIES } from "../lib/question";
import { questionCategoryLocation } from "../lib/questionRoutes";
import type { Category } from "../types/question";

const props = defineProps<{
  category?: Category;
  tag?: string;
  unansweredCount: number | null;
}>();

const categoryItems = [
  { value: undefined, label: "すべて" },
  ...QUESTION_CATEGORIES.map((value) => ({ value, label: value })),
];

const route = useRoute();
const homeQuery = computed(() => (route.name === "home" ? route.query : undefined));

const unansweredActive = computed(
  () =>
    route.name === "home" &&
    route.query.tab === "unresolved" &&
    route.query.status === "unanswered" &&
    !props.tag &&
    !props.category &&
    !route.query.fullText,
);
const navItems = computed(() => [
  {
    key: "home",
    to: { name: "home" },
    icon: mdiHomeOutline,
    label: "ホーム",
    active: route.name === "home" && !unansweredActive.value && !props.tag && !props.category,
  },
  {
    key: "unanswered",
    to: { name: "home", query: { tab: "unresolved", status: "unanswered" } },
    icon: mdiHelpCircleOutline,
    label: "未回答の質問（全体）",
    active: unansweredActive.value,
    badge: props.unansweredCount ?? undefined,
  },
  {
    key: "ranking",
    to: { name: "ranking" },
    icon: mdiTrophyOutline,
    label: "ランキング / マスター",
    active: false,
  },
]);
</script>

<style scoped>
.sidebar {
  padding: 20px 16px;
}

.nav-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.nav-item.v-list-item--active {
  background-color: var(--primary-soft);
  border-left: 3px solid var(--primary);
  border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
}

.nav-item.v-list-item--active :deep(.v-list-item__overlay) {
  opacity: 0;
}

.nav-item.v-list-item--active .nav-title {
  font-weight: 700;
}

.count-chip {
  min-width: 24px;
  justify-content: center;
  font-size: 11px;
  font-weight: 600;
}

.nav-item.v-list-item--active .count-chip {
  border-color: transparent;
}

.section-title {
  margin: 0 0 6px;
  padding: 0 10px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-muted);
}

.category-item {
  padding-inline: 10px;
}

.category-dot {
  width: 7px;
  height: 7px;
  border-radius: 9999px;
  background-color: var(--text-muted);
}

.category-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
}

.category-item.v-list-item--active .category-label {
  font-weight: 700;
  color: var(--text);
}

.category-item.v-list-item--active .category-dot {
  background-color: var(--primary);
}

@media (max-width: 959.98px) {
  .sidebar {
    padding: 0;
  }

  .categories {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .category-item {
    max-width: 100%;
    border-radius: var(--radius-sm);
  }
}
</style>
