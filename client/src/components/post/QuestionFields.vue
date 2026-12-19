<template>
  <FormField v-slot="{ id }" label="タイトル" :required="creating" :counter="titleCounter">
    <v-text-field
      :id="id"
      :model-value="draft.title"
      :placeholder="creating ? '質問タイトルを入力' : undefined"
      :required="creating"
      :disabled="disabled"
      :error-messages="titleError"
      hide-details="auto"
      @update:model-value="draft = { ...draft, title: $event }"
    />
  </FormField>

  <div :class="creating ? 'meta-row' : 'meta-stack'">
    <FormField v-slot="{ id }" label="カテゴリ" :required="creating" class="category-field">
      <v-select
        :id="id"
        :model-value="draft.category"
        :placeholder="creating ? 'カテゴリを選択' : undefined"
        :items="CATEGORIES"
        item-title="label"
        item-value="slug"
        :menu-icon="mdiChevronDown"
        :required="creating"
        :disabled="disabled"
        class="category-select"
        @update:model-value="draft = { ...draft, category: $event }"
      />
    </FormField>

    <FormField v-slot="{ id }" label="タグ" class="tag-field">
      <QuestionTagInput
        v-model:input-error="tagInputError"
        :input-id="id"
        :model-value="draft.tags"
        :disabled="disabled"
        :error-message="tagsError"
        @update:model-value="draft = { ...draft, tags: $event }"
      />
    </FormField>
  </div>
</template>

<script setup lang="ts">
import { mdiChevronDown } from "@mdi/js";
import { computed } from "vue";

import FormField from "@/components/common/FormField.vue";
import QuestionTagInput from "@/components/tag/QuestionTagInput.vue";
import { MAX_TITLE_LENGTH, postTextLength } from "@/lib/post";
import { CATEGORIES } from "@/lib/question";
import type { QuestionDraft } from "@/types/question";

const draft = defineModel<QuestionDraft>({ required: true });
const tagInputError = defineModel<string>("tagInputError", { default: "" });
defineProps<{ creating?: boolean; disabled: boolean; titleError: string; tagsError?: string }>();

const titleCounter = computed(() => `${postTextLength(draft.value.title)} / ${MAX_TITLE_LENGTH}`);
</script>

<style scoped>
.meta-stack {
  display: contents;
}

.meta-row {
  display: grid;
  grid-template-columns: 200px minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}

.category-select {
  max-width: 240px;
}

.meta-row .category-select {
  max-width: none;
}

@media (max-width: 599.98px) {
  .meta-row {
    grid-template-columns: minmax(0, 1fr);
    gap: 16px;
  }
}
</style>
