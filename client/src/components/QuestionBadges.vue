<template>
  <div class="badge-row">
    <QuestionBadge type="status">{{ QUESTION_STATUS_LABELS[question.status] }}</QuestionBadge>
    <QuestionBadge v-if="question.answerCount === 0" type="status">未回答</QuestionBadge>
    <QuestionBadge v-if="question.category" type="category">
      {{ question.category }}
    </QuestionBadge>
    <RouterLink
      v-for="tag in question.tags"
      :key="tag"
      class="tag"
      :to="questionTagLocation(tag, route.name === 'home' ? route.query : undefined)"
    >
      #{{ tag }}
    </RouterLink>
  </div>
</template>

<script setup lang="ts">
import { RouterLink, useRoute } from "vue-router";

import { QUESTION_STATUS_LABELS } from "../lib/question";
import { questionTagLocation } from "../lib/questionRoutes";
import type { QuestionSummary } from "../types/question";
import QuestionBadge from "./QuestionBadge.vue";

defineProps<{ question: QuestionSummary }>();
const route = useRoute();
</script>

<style scoped>
.badge-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.tag {
  color: var(--primary);
  font-size: 13px;
  overflow-wrap: anywhere;
  text-decoration: none;
}

.tag:hover {
  text-decoration: underline;
}
</style>
