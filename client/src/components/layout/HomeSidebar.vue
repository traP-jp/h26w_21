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
            :disabled="item.disabled"
            :aria-current="item.active ? 'page' : undefined"
            color="primary"
            class="nav-item"
            @click="emit('navigate')"
          >
            <template #prepend>
              <v-icon :icon="item.icon" size="18" />
            </template>
            <v-list-item-title class="nav-title">{{ item.label }}</v-list-item-title>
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
          v-for="item in CATEGORIES"
          :key="item.slug"
          :active="isCategoryActive(item.slug)"
          :aria-current="isCategoryActive(item.slug) ? 'true' : undefined"
          class="category-item"
          :to="questionCategoryLocation(item.slug, categoryBaseQuery)"
          :replace="route.name === 'home'"
          @click="emit('navigate')"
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
import { mdiAccountOutline, mdiHomeOutline } from "@mdi/js";
import { computed, onMounted } from "vue";
import { useRoute } from "vue-router";

import { useMe } from "@/composables/useMe";
import { CATEGORIES } from "@/lib/question";
import {
  parseQuestionSearchQuery,
  questionAuthorLocation,
  questionCategoryLocation,
} from "@/lib/questionRoutes";
import type { Category } from "@/types/question";

const props = defineProps<{
  category?: Category;
  tag?: string;
  author?: string;
}>();

const emit = defineEmits<{ navigate: [] }>();

const { me, loadMe } = useMe();
onMounted(() => {
  void loadMe();
});

const route = useRoute();
const mineActive = computed(
  () =>
    route.name === "home" &&
    !!me.value &&
    props.author === me.value.traqId &&
    !props.category &&
    !props.tag,
);

const categoryBaseQuery = computed(() => {
  if (route.name !== "home") return undefined;
  if (!mineActive.value) return route.query;
  // 検索中のカテゴリ選択では質問者の絞り込みも維持する。
  if (parseQuestionSearchQuery(route.query).query) return route.query;
  const { author: _author, ...rest } = route.query;
  return rest;
});

const navItems = computed(() => [
  {
    key: "home",
    to: { name: "home" },
    icon: mdiHomeOutline,
    label: "ホーム",
    disabled: false,
    active:
      route.name === "home" && !mineActive.value && !props.category && !props.tag && !props.author,
  },
  {
    key: "mine",
    to: me.value ? questionAuthorLocation(me.value.traqId) : { name: "home" },
    icon: mdiAccountOutline,
    label: "自分の質問",
    disabled: !me.value,
    active: mineActive.value,
  },
]);

function isCategoryActive(value: Category) {
  return route.name === "home" && props.category === value;
}
</script>

<style scoped>
.sidebar {
  padding: 16px 12px;
}

.nav-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.nav-item {
  border-left: 3px solid transparent;
  border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
}

.nav-item.v-list-item--active {
  background-color: var(--primary-soft);
  border-left-color: var(--primary);
}

.nav-item.v-list-item--active :deep(.v-list-item__overlay) {
  opacity: 0;
}

.nav-item.v-list-item--active .nav-title {
  font-weight: 700;
}

.nav-title {
  font-size: 13px;
  font-weight: 500;
}

.section-title {
  margin: 0 0 6px;
  padding: 0 10px;
  font-size: 12px;
  font-weight: 700;
  color: var(--text-muted);
}

.category-item {
  min-height: 32px;
  padding-inline: 10px;
  border-radius: var(--radius-sm);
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

.category-item.v-list-item--active {
  background-color: var(--primary-soft);
}

.category-item.v-list-item--active :deep(.v-list-item__overlay) {
  opacity: 0;
}

.category-item.v-list-item--active .category-label {
  font-weight: 700;
  color: var(--primary);
}

.category-item.v-list-item--active .category-dot {
  background-color: var(--primary);
}
</style>
