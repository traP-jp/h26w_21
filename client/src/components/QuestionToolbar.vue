<template>
  <div class="toolbar">
    <h1>質問一覧</h1>
    <v-select
      v-model="sort"
      :items="QUESTION_SORTS"
      item-title="label"
      item-value="value"
      :menu-icon="mdiChevronDown"
      single-line
      label="並び替え"
      class="sort"
    />
  </div>
</template>

<script setup lang="ts">
import { mdiChevronDown } from "@mdi/js";

import { QUESTION_SORTS } from "../lib/question";
import type { QuestionSort } from "../types/question";

const sort = defineModel<QuestionSort>("sort", { required: true });
</script>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

h1 {
  font-size: 18px;
}

.sort {
  flex: 0 0 152px;
}
</style>
