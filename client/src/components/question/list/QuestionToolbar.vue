<template>
  <div class="toolbar">
    <div class="toolbar-inner">
      <v-tabs
        :model-value="tab"
        aria-label="ステータス切り替え"
        color="primary"
        height="44"
        :gap="4"
        class="tabs"
        @update:model-value="onTabUpdate"
      >
        <v-tab
          v-for="item in QUESTION_TABS"
          :key="item.value"
          :value="item.value"
          :ripple="false"
          min-width="0"
          class="tab-item"
        >
          {{ item.label }}
        </v-tab>
      </v-tabs>

      <div class="search-controls">
        <v-select
          v-model="mode"
          :items="searchModes"
          :menu-icon="mdiChevronDown"
          :menu-props="{
            width: 'min(302px, calc(100vw - 40px))',
            contentClass: 'question-select-menu search-mode-menu',
          }"
          single-line
          aria-label="検索方法"
          class="mode-select"
        />
        <v-select
          v-model="sort"
          :items="sortItems"
          :menu-props="{ contentClass: 'question-select-menu' }"
          item-title="label"
          item-value="value"
          :menu-icon="mdiChevronDown"
          single-line
          aria-label="並び替え"
          class="sort-select"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { mdiCheck, mdiChevronDown } from "@mdi/js";
import { computed } from "vue";

import { QUESTION_SORTS, QUESTION_TABS, type QuestionTab } from "@/lib/question";
import type { QuestionSort, SearchMode } from "@/types/question";

const props = defineProps<{
  tab: QuestionTab;
  hasSearchText: boolean;
}>();

const mode = defineModel<SearchMode>("mode", { required: true });
const searchModes = computed(() => [
  {
    title: "字句検索",
    value: "lexical",
    props: {
      subtitle: "キーワードと一致",
      appendIcon: mode.value === "lexical" ? mdiCheck : undefined,
    },
  },
  {
    title: "ベクトル検索",
    value: "vector",
    props: {
      subtitle: "意味の関連度で検索",
      appendIcon: mode.value === "vector" ? mdiCheck : undefined,
    },
  },
]);

const sortItems = computed(() => {
  const hint =
    mode.value === "lexical"
      ? "ベクトル検索のみ"
      : !props.hasSearchText
        ? "検索語を入力してください"
        : undefined;
  return QUESTION_SORTS.map((item) =>
    item.value === "relevance" && hint
      ? { ...item, props: { disabled: true, "aria-disabled": true, subtitle: hint } }
      : item,
  );
});

const emit = defineEmits<{
  "update:tab": [value: QuestionTab];
}>();

const sort = defineModel<QuestionSort>("sort", { required: true });

function onTabUpdate(value: unknown) {
  if (QUESTION_TABS.some((item) => item.value === value)) {
    emit("update:tab", value as QuestionTab);
  }
}
</script>

<style scoped>
.toolbar {
  container-type: inline-size;
  border-bottom: 1px solid var(--border);
}

.toolbar-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
}

.tabs {
  min-width: 0;
}

.tab-item {
  padding-inline: 12px;
  font-size: 14px;
}

.tab-item.v-tab--selected {
  font-weight: 700;
}

.tab-item:not(.v-tab--selected) {
  color: var(--text-secondary);
}

.search-controls {
  display: flex;
  gap: 10px;
  margin-left: auto;
  padding-bottom: 6px;
  width: 306px;
  max-width: 100%;
}

.search-controls :deep(.v-select) {
  flex: 1 1 0;
  min-width: 0;
}

.search-controls :deep(.v-field) {
  font-weight: 500;
  font-size: 13px;
}

.search-controls :deep(.v-field__input) {
  min-height: 34px;
  padding-block: 0;
}

/*
 * タブ（約316px）とセレクト（306px）を横並びにすると 640px に収まる。
 * 640px より狭まったときにセレクトを全幅にし、その結果として 2 段目に折り返す。
 * レイアウトの変更に伴う描画崩れを避けるため、画面幅ではなくツールバーの幅で測定する。
 */
@container (max-width: 640px) {
  .toolbar-inner {
    flex-wrap: wrap;
  }
  .search-controls {
    width: 100%;
  }
  .search-controls .mode-select {
    flex-grow: 1.4;
  }
}

@media (max-width: 370px) {
  .search-controls .mode-select {
    flex-grow: 1.12;
  }

  .search-controls :deep(.v-field) {
    --v-field-padding-start: 8px;
    --v-field-padding-end: 8px;
  }
}

/* メニューはツールバーの外に描画されるため、専用クラスで対象を絞る。 */
:global(.question-select-menu .v-list-item--active) {
  background-color: var(--primary-soft);
  color: var(--primary);
}

:global(.question-select-menu .v-list-item--active > .v-list-item__overlay) {
  opacity: 0;
}

:global(.question-select-menu .v-list-item--active .v-list-item-title) {
  font-weight: 700;
}

:global(.search-mode-menu .v-list) {
  padding: 6px;
}

:global(.search-mode-menu .v-list-item) {
  min-height: 64px;
}

:global(.search-mode-menu .v-list-item-subtitle) {
  color: var(--text-secondary);
  opacity: 1;
  font-size: 12px;
}
</style>
