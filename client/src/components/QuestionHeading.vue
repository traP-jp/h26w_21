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

    <button
      type="button"
      class="interest-pill"
      :class="{ 'is-active': question.interested }"
      :disabled="disabled"
      :aria-pressed="question.interested"
      aria-label="気になる"
      :aria-describedby="interestCountId"
      @click="emit('toggle-interest')"
    >
      <v-icon
        :icon="question.interested ? mdiStar : mdiStarOutline"
        size="15"
        :color="question.interested ? 'primary' : 'muted'"
      />
      <span>気になる</span>
      <span :id="interestCountId" class="interest-count">
        {{ question.interestCount }}
        <span class="d-sr-only">件</span>
      </span>
    </button>
  </div>

  <h1>{{ question.title }}</h1>
</template>

<script setup lang="ts">
import { mdiCheckCircleOutline, mdiStar, mdiStarOutline } from "@mdi/js";
import { useId } from "vue";

import type { QuestionDetail } from "../types/question";
import QuestionBadges from "./QuestionBadges.vue";

defineProps<{
  question: QuestionDetail;
  disabled?: boolean;
}>();

const emit = defineEmits<{ "toggle-interest": [] }>();
const interestCountId = useId();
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

.interest-pill {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding-inline: 10px;
  border: 0;
  border-radius: 9999px;
  background-color: var(--subtle);
  font-size: 12px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  line-height: 16px;
  color: var(--text-secondary);
  cursor: pointer;
  white-space: nowrap;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.interest-pill:hover:not(:disabled) {
  background-color: var(--border);
}

.interest-pill.is-active {
  background-color: var(--primary-soft);
  font-weight: 700;
  color: var(--primary);
}

.interest-count {
  min-width: 2ch;
  text-align: center;
  font-weight: 600;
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
