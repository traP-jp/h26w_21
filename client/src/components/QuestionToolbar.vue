<template>
  <div class="toolbar">
    <v-tabs
      :model-value="tab"
      aria-label="ビュー切り替え"
      color="primary"
      height="38"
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

    <div class="filter-row">
      <div class="filter-group">
        <v-select
          v-model="level"
          v-bind="selectProps"
          :items="QUESTION_LEVEL_FILTERS"
          label="レベルで絞り込み"
          class="filter-select is-level"
        />

        <v-select
          v-model="status"
          v-bind="selectProps"
          :items="QUESTION_STATUS_FILTERS"
          label="ステータスで絞り込み"
          class="filter-select is-status"
        />
      </div>

      <v-select
        v-if="tab !== 'trending'"
        v-model="sort"
        v-bind="selectProps"
        :items="QUESTION_SORTS"
        label="並び替え"
        class="filter-select is-sort"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { mdiChevronDown } from "@mdi/js";

import {
  QUESTION_LEVEL_FILTERS,
  QUESTION_SORTS,
  QUESTION_STATUS_FILTERS,
  QUESTION_TABS,
  isQuestionTab,
  type QuestionLevelFilter,
  type QuestionSort,
  type QuestionStatusFilter,
  type QuestionTab,
} from "../lib/question";

defineProps<{
  tab: QuestionTab;
}>();

const emit = defineEmits<{
  "update:tab": [value: QuestionTab];
}>();

const level = defineModel<QuestionLevelFilter>("level", { required: true });
const status = defineModel<QuestionStatusFilter>("status", { required: true });
const sort = defineModel<QuestionSort>("sort", { required: true });

const selectProps = {
  itemTitle: "label",
  itemValue: "value",
  menuIcon: mdiChevronDown,
  singleLine: true,
} as const;

function onTabUpdate(value: unknown) {
  if (isQuestionTab(value)) {
    emit("update:tab", value);
  }
}
</script>

<style scoped>
.toolbar {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.tabs {
  box-shadow: inset 0 -1px 0 var(--border);
}

.tab-item {
  padding-inline: 12px;
  font-size: 13px;
}

.tab-item.v-tab--selected {
  font-weight: 700;
}

.tab-item:not(.v-tab--selected) {
  color: var(--text-secondary);
}

.filter-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.filter-group {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.filter-select {
  flex: 0 0 auto;
}

.filter-select.is-level {
  width: 168px;
}

.filter-select.is-status {
  width: 228px;
}

.filter-select.is-sort {
  width: 152px;
}

.filter-select :deep(.v-field) {
  font-weight: 500;
}
</style>
