<template>
  <v-alert v-if="errorMessage" type="error" variant="tonal">
    <div class="error-row">
      <span>{{ errorMessage }}</span>
      <v-btn size="small" variant="outlined" color="error" @click="emit('retry')"> 再試行 </v-btn>
    </div>
  </v-alert>

  <v-sheet v-else-if="isLoading && questions.length === 0" border class="status-box" role="status">
    <v-progress-circular indeterminate color="primary" size="24" width="2" aria-hidden="true" />
    <span>読み込み中...</span>
  </v-sheet>

  <ul
    v-else-if="questions.length > 0"
    class="question-grid"
    :class="{ 'is-loading': isLoading }"
    :aria-busy="isLoading"
    :inert="isLoading"
  >
    <li v-for="question in questions" :key="question.id" class="question-item">
      <QuestionCard :question="question" @toggle-interest="emit('toggle-interest', $event)" />
    </li>
  </ul>

  <v-sheet v-else border class="status-box" role="status">
    条件に一致する質問がありません。
  </v-sheet>
</template>

<script setup lang="ts">
import type { QuestionSummary } from "../types/question";
import QuestionCard from "./QuestionCard.vue";

defineProps<{
  questions: QuestionSummary[];
  isLoading: boolean;
  errorMessage: string;
}>();

const emit = defineEmits<{
  retry: [];
  "toggle-interest": [questionId: number];
}>();
</script>

<style scoped>
.error-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.question-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr));
  gap: 16px;
  margin: 0;
  padding: 0;
  list-style: none;
  transition: opacity 0.15s ease;
}

.question-grid.is-loading {
  opacity: 0.6;
  pointer-events: none;
}

.question-item {
  min-width: 0;
}

.status-box {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 142px;
  padding: 32px 24px;
  border-radius: var(--radius-md);
  font-size: 14px;
  color: var(--text-secondary);
}
</style>
