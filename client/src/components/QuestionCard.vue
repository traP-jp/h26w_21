<template>
  <v-card tag="article" variant="flat" border class="card">
    <div class="badge-row">
      <QuestionBadge type="status">{{ statusLabel }}</QuestionBadge>
      <QuestionBadge type="category">{{ question.category }}</QuestionBadge>
    </div>

    <h2 class="card-title">
      <RouterLink
        :to="{ name: 'question-detail', params: { id: question.id } }"
        class="card-title-link"
      >
        {{ question.title }}
      </RouterLink>
    </h2>

    <div class="card-footer">
      <span class="author">{{ question.author }}</span>

      <div class="metrics">
        <span class="answer-count">
          <v-icon :icon="mdiCommentOutline" size="14" color="muted" />
          <span class="d-sr-only">回答数</span>
          {{ question.answerCount }}
          <span class="d-sr-only">件</span>
        </span>

        <v-btn
          variant="flat"
          :color="question.interested ? 'primary-soft' : undefined"
          border
          size="small"
          height="32"
          min-width="0"
          :aria-pressed="question.interested"
          aria-label="気になる"
          :aria-describedby="interestCountId"
          class="interest-button"
          :class="{ 'is-active': question.interested }"
          @click="emit('toggle-interest', question.id)"
        >
          <template #prepend>
            <v-icon
              :icon="question.interested ? mdiStar : mdiStarOutline"
              size="14"
              :color="question.interested ? 'primary' : 'muted'"
            />
          </template>
          <span :id="interestCountId">
            {{ question.interestCount }}
            <span class="d-sr-only">件</span>
          </span>
        </v-btn>
      </div>
    </div>
  </v-card>
</template>

<script setup lang="ts">
import { mdiCommentOutline, mdiStar, mdiStarOutline } from "@mdi/js";
import { computed, useId } from "vue";
import { RouterLink } from "vue-router";

import { getDisplayStatus, QUESTION_STATUS_LABELS } from "../lib/question";
import type { QuestionSummary } from "../types/question";
import QuestionBadge from "./QuestionBadge.vue";

const props = defineProps<{
  question: QuestionSummary;
}>();

const emit = defineEmits<{
  "toggle-interest": [questionId: number];
}>();

const interestCountId = useId();
const statusLabel = computed(() => QUESTION_STATUS_LABELS[getDisplayStatus(props.question)]);
</script>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: 100%;
  min-height: 142px;
  padding: 18px;
  border-color: var(--border-card);
  border-radius: var(--radius-md);
}

.badge-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.card-title {
  flex: 1;
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  line-height: 24px;
}

.card-title-link {
  display: block;
  color: inherit;
  text-decoration: none;
  transition: color 0.15s ease;
}

.card-title-link:hover {
  color: var(--primary);
  text-decoration: underline;
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  height: 32px;
}

.author {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
  font-weight: 500;
  color: var(--text-secondary);
}

.metrics {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 10px;
}

.answer-count {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 500;
  color: var(--text-secondary);
}

.interest-button {
  padding-inline: 10px;
}

.interest-button:not(.is-active) {
  color: var(--text-secondary);
}

.interest-button :deep(.v-btn__prepend) {
  margin-inline: 0 4px;
}

.interest-button.is-active {
  border-color: var(--primary-border);
}
</style>
