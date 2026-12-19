<template>
  <div class="badge-row">
    <QuestionBadge :type="status">
      {{ status === "unanswered" ? "未回答" : QUESTION_STATUS_LABELS[status] }}
    </QuestionBadge>
    <QuestionBadge type="category">{{ categoryInfo(question.category).label }}</QuestionBadge>
    <QuestionTags :tags="question.tags" />
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";

import QuestionTags from "@/components/tag/QuestionTags.vue";
import { QUESTION_STATUS_LABELS, categoryInfo } from "@/lib/question";
import type { QuestionSummary } from "@/types/question";

import QuestionBadge from "./QuestionBadge.vue";

const props = defineProps<{ question: QuestionSummary }>();
const status = computed(() =>
  props.question.status === "open" && props.question.answerCount === 0
    ? "unanswered"
    : props.question.status,
);
</script>

<style scoped>
.badge-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
</style>
