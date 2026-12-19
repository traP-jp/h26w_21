<template>
  <div class="badge-row" :class="{ 'card-header': card }">
    <span v-if="card" class="category">
      <v-icon :icon="mdiFolderOutline" size="16" aria-hidden="true" />
      {{ question.category }}
    </span>
    <QuestionBadge :type="status">
      <v-icon
        v-if="card && status === 'closed'"
        :icon="mdiCheckCircleOutline"
        size="16"
        aria-hidden="true"
        class="mr-1"
      />
      {{ status === "unanswered" ? "未回答" : QUESTION_STATUS_LABELS[status] }}
    </QuestionBadge>
    <template v-if="!card">
      <QuestionBadge type="category">{{ question.category }}</QuestionBadge>
      <QuestionTags :tags="question.tags" />
    </template>
  </div>
</template>

<script setup lang="ts">
import { mdiCheckCircleOutline, mdiFolderOutline } from "@mdi/js";
import { computed } from "vue";

import QuestionTags from "@/components/tag/QuestionTags.vue";
import { QUESTION_STATUS_LABELS } from "@/lib/question";
import type { QuestionSummary } from "@/types/question";

import QuestionBadge from "./QuestionBadge.vue";

const props = defineProps<{ question: QuestionSummary; card?: boolean }>();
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
.card-header {
  justify-content: space-between;
}
.category {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 13px;
  color: var(--text-secondary);
  font-weight: 500;
}
</style>
