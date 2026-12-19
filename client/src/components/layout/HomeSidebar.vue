<template>
  <aside class="sidebar">
    <nav aria-label="メインメニュー">
      <ul class="side-list">
        <li v-for="item in navItems" :key="item.key">
          <v-list-item
            :to="item.to"
            :active="item.active"
            :disabled="item.disabled"
            :aria-current="item.active ? 'page' : undefined"
            :prepend-gap="8"
            class="side-item"
            @click="emit('navigate')"
          >
            <template #prepend>
              <v-icon :icon="item.icon" size="18" class="side-icon" />
            </template>
            <v-list-item-title class="side-label">{{ item.label }}</v-list-item-title>
          </v-list-item>
        </li>
      </ul>
    </nav>

    <v-divider />

    <section aria-labelledby="sidebar-category-heading">
      <h2 id="sidebar-category-heading" class="section-title">カテゴリ</h2>
      <ul class="side-list">
        <li v-for="item in CATEGORIES" :key="item.slug">
          <v-list-item
            :to="questionCategoryLocation(item.slug, categoryBaseQuery)"
            :replace="route.name === 'home'"
            :active="isCategoryActive(item.slug)"
            :aria-current="isCategoryActive(item.slug) ? 'true' : undefined"
            :prepend-gap="8"
            :style="{ '--item-color': item.color }"
            class="side-item"
            @click="emit('navigate')"
          >
            <template #prepend>
              <v-icon :icon="item.icon" size="18" class="side-icon" />
            </template>
            <v-list-item-title class="side-label">{{ item.label }}</v-list-item-title>
          </v-list-item>
        </li>
      </ul>
    </section>
  </aside>
</template>

<script setup lang="ts">
import { mdiHelp, mdiHome, mdiStar } from "@mdi/js";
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
  tags?: string[];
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
    !props.tags?.length,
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
    icon: mdiHome,
    label: "ホーム",
    disabled: false,
    active:
      route.name === "home" &&
      !mineActive.value &&
      !props.category &&
      !props.tags?.length &&
      !props.author,
  },
  {
    key: "mine",
    to: me.value ? questionAuthorLocation(me.value.traqId) : { name: "home" },
    icon: mdiHelp,
    label: "自分の質問",
    disabled: !me.value,
    active: mineActive.value,
  },
  {
    // 気になる質問の一覧は未実装のため、項目だけ置いておく。
    key: "interested",
    to: undefined,
    icon: mdiStar,
    label: "気になる質問",
    disabled: true,
    active: false,
  },
]);

// 一覧では絞り込み中のカテゴリ、詳細では表示中の質問のカテゴリを選択中として扱う。
function isCategoryActive(value: Category) {
  return props.category === value;
}
</script>

<style scoped>
.sidebar {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 20px 16px;
}

.side-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.side-item {
  --item-color: var(--primary);
  min-height: 40px;
  padding-inline: 12px;
  border-radius: var(--radius-sm);
}

.side-icon {
  color: var(--text-secondary);
  opacity: 1;
}

.side-label {
  font-size: 13px;
  font-weight: 500;
}

.side-item.v-list-item--active {
  background-color: color-mix(in srgb, var(--item-color) 10%, transparent);
  color: var(--item-color);
}

.side-item.v-list-item--active :deep(.v-list-item__overlay) {
  opacity: 0;
}

.side-item.v-list-item--active :is(.side-icon, .side-label) {
  color: inherit;
}

.side-item.v-list-item--active .side-label {
  font-weight: 700;
}

.section-title {
  margin: 0 0 8px;
  padding: 0 12px;
  font-size: 12px;
  font-weight: 700;
  line-height: 16px;
  color: var(--text-muted);
}
</style>
