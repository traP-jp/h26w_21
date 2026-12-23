<template>
  <div class="summary-bar">
    <div class="summary-left">
      <template v-if="total !== undefined">
        <span class="result-count">検索結果 {{ total.toLocaleString("ja-JP") }} 件</span>
        <span class="summary-divider" aria-hidden="true" />
      </template>

      <div class="chip-list">
        <span v-for="chip in chips" :key="chip.id" class="filter-chip">
          <v-icon v-if="chip.icon" :icon="chip.icon" size="13" color="primary-text" />
          <span v-if="chip.label" class="chip-key">{{ chip.label }}</span>
          <span class="chip-value">{{ chip.value }}</span>
          <button
            type="button"
            class="chip-remove"
            :aria-label="chip.removeLabel"
            @click="emit('remove', chip.key, chip.tag)"
          >
            <v-icon :icon="mdiClose" size="13" />
          </button>
        </span>
      </div>
    </div>

    <v-btn
      variant="text"
      height="36"
      color="primary-text"
      class="clear-all-btn"
      @click="emit('clear-all')"
    >
      条件をすべてクリア
    </v-btn>
  </div>
</template>

<script setup lang="ts">
import { mdiClose, mdiCreationOutline, mdiMagnify } from "@mdi/js";
import { computed } from "vue";

import {
  categoryInfo,
  DEFAULT_QUESTION_TAB,
  QUESTION_TABS,
  type QuestionTab,
} from "@/lib/question";
import type { Category, SearchMode } from "@/types/question";

type FilterKey = "tab" | "query" | "category" | "tag" | "author";

const props = defineProps<{
  total?: number;
  tab: QuestionTab;
  query?: string;
  mode: SearchMode;
  category?: Category;
  tags: string[];
  author?: string;
}>();

const emit = defineEmits<{
  remove: [key: FilterKey, tag?: string];
  "clear-all": [];
}>();

const chips = computed(() => {
  const list: {
    id: string;
    key: FilterKey;
    /** タグのチップのとき、外すタグ。 */
    tag?: string;
    icon?: string;
    label?: string;
    value: string;
    removeLabel: string;
  }[] = [];

  if (props.query) {
    const vector = props.mode === "vector";
    list.push({
      id: "query",
      key: "query",
      icon: vector ? mdiCreationOutline : mdiMagnify,
      label: vector ? "ベクトル検索:" : undefined,
      value: props.query,
      removeLabel: "検索語を解除",
    });
  }
  if (props.category) {
    list.push({
      id: "category",
      key: "category",
      label: "カテゴリ:",
      value: categoryInfo(props.category).label,
      removeLabel: "カテゴリ絞り込みを解除",
    });
  }
  for (const tag of props.tags) {
    list.push({
      id: `tag:${tag}`,
      key: "tag",
      tag,
      label: "タグ:",
      value: `#${tag}`,
      removeLabel: `タグ「${tag}」の絞り込みを解除`,
    });
  }
  if (props.author) {
    list.push({
      id: "author",
      key: "author",
      label: "質問者:",
      value: `@${props.author}`,
      removeLabel: "質問者絞り込みを解除",
    });
  }
  const tab = QUESTION_TABS.find((t) => t.value === props.tab);
  if (tab && tab.value !== DEFAULT_QUESTION_TAB)
    list.push({
      id: "tab",
      key: "tab",
      label: "状態:",
      value: tab.label,
      removeLabel: "ステータス絞り込みを解除",
    });
  return list;
});
</script>

<style scoped>
.summary-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 12px;
  padding-block: 4px;
}

.summary-left {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.result-count {
  font-size: 13px;
  font-weight: 700;
  line-height: 18px;
  color: var(--text);
  white-space: nowrap;
}

.summary-divider {
  width: 1px;
  height: 16px;
  background-color: var(--border);
}

.chip-list {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.filter-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  padding: 3px 6px 3px 8px;
  border-radius: 9999px;
  background-color: var(--primary-soft);
  font-size: 12px;
  line-height: 16px;
}

.chip-key {
  font-size: 11px;
  font-weight: 500;
  color: var(--text-secondary);
}

.chip-value {
  font-weight: 700;
  color: var(--primary-text);
  overflow-wrap: anywhere;
}

.chip-remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 2px;
  border: 0;
  border-radius: 9999px;
  background: transparent;
  color: var(--primary-text);
  cursor: pointer;
}

.chip-remove:hover {
  background-color: rgba(var(--v-theme-primary), 0.12);
}

/* 薄赤の上に乗るため、既定のホバーの濃さ (4%) では見えにくい。 */
.clear-all-btn {
  --v-hover-opacity: 0.08;
}
</style>
