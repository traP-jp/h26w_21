<template>
  <PostField v-slot="{ id }" label="タイトル" :required="creating">
    <v-text-field
      :id="id"
      :model-value="draft.title"
      single-line
      :required="creating"
      :disabled="disabled"
      :error-messages="titleError"
      hide-details="auto"
      @update:model-value="draft = { ...draft, title: $event }"
    />
  </PostField>

  <PostField
    v-if="creating || draft.category !== undefined"
    v-slot="{ id }"
    label="カテゴリ"
    :required="creating"
  >
    <v-select
      :id="id"
      :model-value="draft.category"
      :placeholder="creating ? 'カテゴリを選択' : undefined"
      :items="QUESTION_CATEGORIES"
      :menu-icon="mdiChevronDown"
      single-line
      :required="creating"
      :disabled="disabled"
      class="category-select"
      @update:model-value="draft = { ...draft, category: $event }"
    />
  </PostField>

  <PostField v-slot="{ id }" label="タグ">
    <QuestionTagInput
      :input-id="id"
      :model-value="draft.tags"
      :disabled="disabled"
      @update:model-value="draft = { ...draft, tags: $event }"
    />
  </PostField>
</template>

<script setup lang="ts">
import { mdiChevronDown } from "@mdi/js";

import { QUESTION_CATEGORIES } from "../lib/question";
import type { QuestionDraft } from "../types/question";
import PostField from "./PostField.vue";
import QuestionTagInput from "./QuestionTagInput.vue";

const draft = defineModel<QuestionDraft>({ required: true });
defineProps<{ creating?: boolean; disabled: boolean; titleError: string }>();
</script>

<style scoped>
.category-select {
  max-width: var(--category-width, 240px);
}
</style>
