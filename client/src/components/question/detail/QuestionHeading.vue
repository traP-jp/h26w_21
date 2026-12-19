<template>
  <div v-if="question.status !== 'open'" class="closed-notice" role="status">
    <v-icon :icon="mdiCheckCircleOutline" size="18" aria-hidden="true" />
    <p class="closed-notice-text">
      <strong>この質問は閉じられています</strong>
      <span>引き続き回答の投稿や編集・リアクションができます</span>
    </p>
  </div>

  <div class="heading-top">
    <QuestionBadges :question="question" />

    <QuestionInterestButton
      :question="question"
      :disabled="disabled"
      @toggle="emit('toggle-interest')"
    />
  </div>

  <h1>{{ question.title }}</h1>
</template>

<script setup lang="ts">
import { mdiCheckCircleOutline } from "@mdi/js";

import QuestionBadges from "@/components/question/QuestionBadges.vue";
import QuestionInterestButton from "@/components/question/QuestionInterestButton.vue";
import type { QuestionDetail } from "@/types/question";

defineProps<{
  question: QuestionDetail;
  disabled?: boolean;
}>();

const emit = defineEmits<{ "toggle-interest": [] }>();
</script>

<style scoped>
.closed-notice {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  border-radius: var(--radius-sm);
  background-color: #e7f7ef;
  color: #156848;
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
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

h1 {
  margin: 0;
  overflow-wrap: anywhere;
  font-weight: 700;
  font-size: 22px;
  line-height: 32px;
}

@media (max-width: 599.98px) {
  h1 {
    font-size: 19px;
    line-height: 28px;
  }
}
</style>
