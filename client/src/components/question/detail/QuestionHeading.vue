<template>
  <div v-if="question.status !== 'open'" class="closed-notice" role="status">
    <v-icon :icon="mdiCheckCircleOutline" size="18" aria-hidden="true" />
    <p class="closed-notice-text">
      <strong>この質問は閉じられています</strong>
      <span>引き続き回答の投稿や編集・リアクションができます</span>
    </p>
  </div>

  <div class="heading-top">
    <div class="heading-meta">
      <RouterLink
        :to="questionCategoryLocation(question.category)"
        class="category"
        :style="{ color: category.textColor }"
      >
        <v-icon :icon="category.icon" size="18" aria-hidden="true" />
        {{ category.label }}
      </RouterLink>
      <template v-if="question.tags.length">
        <span class="separator" aria-hidden="true">/</span>
        <QuestionTags :tags="question.tags" />
      </template>
    </div>

    <div class="interest-slot">
      <QuestionInterestButton
        :question="question"
        :disabled="disabled"
        @toggle="emit('toggle-interest')"
      />
    </div>
  </div>

  <h1>
    <span class="question-id">#{{ question.id }}</span
    >{{ question.title }}
  </h1>
</template>

<script setup lang="ts">
import { mdiCheckCircleOutline } from "@mdi/js";
import { computed } from "vue";
import { RouterLink } from "vue-router";

import QuestionInterestButton from "@/components/question/QuestionInterestButton.vue";
import QuestionTags from "@/components/tag/QuestionTags.vue";
import { categoryInfo } from "@/lib/question";
import { questionCategoryLocation } from "@/lib/questionRoutes";
import type { QuestionDetail } from "@/types/question";

const props = defineProps<{
  question: QuestionDetail;
  disabled?: boolean;
}>();

const emit = defineEmits<{ "toggle-interest": [] }>();

const category = computed(() => categoryInfo(props.question.category));
</script>

<style scoped>
.closed-notice {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 16px;
  border-radius: var(--radius-sm);
  /* success の緑から作る。小さい文字でも読めるよう、文字は少し暗くする。 */
  background-color: color-mix(in srgb, var(--success) 10%, var(--surface));
  color: color-mix(in srgb, var(--success) 80%, black);
}

.closed-notice-text {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 2px 8px;
  margin: 0;
  font-size: 12px;
  line-height: 18px;
  color: inherit;
}

.closed-notice-text strong {
  font-size: 13px;
}

.heading-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

/* ボタンは文字より背が高いため、高さ 0 の枠の中央に置いて行の高さを文字に合わせる（上下にはみ出す）。 */
.interest-slot {
  display: flex;
  align-items: center;
  height: 0;
  /* 行の中央そのままだと上に寄って見えるため、少しだけ下げる。 */
  transform: translateY(8px);
}

.heading-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
  min-width: 0;
  font-size: 13px;
  line-height: 18px;
}

.category {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-weight: 700;
  text-decoration: none;
}

.category:hover {
  text-decoration: underline;
}

.separator {
  color: var(--border-card);
}

.heading-meta :deep(.tag) {
  font-size: 13px;
  line-height: 18px;
}

h1 {
  margin: 0;
  overflow-wrap: anywhere;
  font-weight: 700;
  font-size: 22px;
  line-height: 32px;
}

.question-id {
  margin-right: 8px;
  color: var(--text-muted);
  opacity: 0.6;
}

@media (max-width: 599.98px) {
  h1 {
    font-size: 19px;
    line-height: 28px;
  }
}
</style>
