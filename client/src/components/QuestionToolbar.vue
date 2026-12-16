<template>
  <div class="toolbar">
    <v-tabs
      :model-value="tab"
      aria-label="ステータス切り替え"
      color="primary"
      height="42"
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

    <div class="sort-wrap">
      <v-select
        v-model="sort"
        :items="QUESTION_SORTS"
        item-title="label"
        item-value="value"
        :menu-icon="mdiChevronDown"
        single-line
        aria-label="並び替え"
        class="sort-select"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { mdiChevronDown } from "@mdi/js";

import { QUESTION_SORTS, QUESTION_TABS, type QuestionTab } from "../lib/question";
import type { QuestionSort } from "../types/question";

defineProps<{
  tab: QuestionTab;
}>();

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
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
  border-bottom: 1px solid var(--border);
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

.sort-wrap {
  padding-bottom: 6px;
  margin-left: auto;
}

.sort-select {
  width: 148px;
}

.sort-select :deep(.v-field) {
  font-weight: 500;
}
</style>
