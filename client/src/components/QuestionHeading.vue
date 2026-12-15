<template>
  <div v-if="question.status !== 'open'" class="closed-notice" role="status">
    <span class="closed-notice-accent" aria-hidden="true" />
    <p class="closed-notice-text">
      <strong>この質問は閉じられています</strong>
      <span>引き続き回答の投稿や、ご自身の投稿の編集ができます</span>
    </p>
  </div>
  <QuestionBadges :question="question" />
  <h1>{{ question.title }}</h1>
</template>

<script setup lang="ts">
import type { QuestionDetail } from "../types/question";
import QuestionBadges from "./QuestionBadges.vue";

defineProps<{ question: QuestionDetail }>();
</script>

<style scoped>
.closed-notice {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px 10px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background-color: var(--subtle);
}

.closed-notice-accent {
  flex-shrink: 0;
  width: 3px;
  height: 20px;
  border-radius: 2px;
  background-color: var(--text-muted);
}

.closed-notice-text {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 2px 8px;
  margin: 0;
  font-size: 12px;
  line-height: 18px;
  color: var(--text-secondary);
}

.closed-notice-text strong {
  font-size: 13px;
  color: var(--text);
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
