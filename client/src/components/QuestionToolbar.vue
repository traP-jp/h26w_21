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
        <SearchField tag-search class="tag-search" />
        <v-select
          v-model="status"
          v-bind="selectProps"
          :items="statusItems"
          label="ステータスで絞り込み"
          class="filter-select is-status"
        />
      </div>

      <v-select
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
import { computed } from "vue";

import {
  QUESTION_SORTS,
  QUESTION_STATUS_FILTERS,
  QUESTION_TABS,
  type QuestionStatusFilter,
  type QuestionTab,
} from "../lib/question";
import type { QuestionSort } from "../types/question";
import SearchField from "./SearchField.vue";

const props = defineProps<{
  tab: QuestionTab;
}>();

const emit = defineEmits<{
  "update:tab": [value: QuestionTab];
}>();

const statusItems = computed(() =>
  QUESTION_STATUS_FILTERS.filter(
    ({ value }) => props.tab === "timeline" || (value !== "open" && value !== "closed"),
  ),
);
const status = defineModel<QuestionStatusFilter>("status", { required: true });
const sort = defineModel<QuestionSort>("sort", { required: true });

const selectProps = {
  itemTitle: "label",
  itemValue: "value",
  menuIcon: mdiChevronDown,
  singleLine: true,
} as const;

function onTabUpdate(value: unknown) {
  if (value === "timeline" || value === "unresolved") {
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

.tag-search {
  width: 220px;
  max-width: 100%;
}

.filter-select.is-status {
  width: 190px;
}

.filter-select.is-sort {
  width: 152px;
}

.filter-select :deep(.v-field) {
  font-weight: 500;
}
</style>
