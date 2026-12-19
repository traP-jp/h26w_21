<template>
  <v-alert v-if="errorMessage" type="error" variant="tonal">
    <div class="error-row">
      <span>{{ errorMessage }}</span>
      <v-btn size="small" variant="outlined" color="error" @click="emit('retry')"> 再試行 </v-btn>
    </div>
  </v-alert>

  <ul v-else-if="isLoading && questions.length === 0" class="question-grid" aria-busy="true">
    <li v-for="n in 4" :key="n" class="question-item">
      <div class="skeleton-card" aria-hidden="true">
        <div class="skeleton-badges">
          <span class="skel skel-badge-sm" />
          <span class="skel skel-badge-md" />
        </div>
        <div class="skeleton-title">
          <span class="skel skel-line-long" />
          <span class="skel skel-line-short" />
        </div>
        <span class="skel skel-badge-lg" />
        <div class="skeleton-footer">
          <div class="skeleton-author">
            <span class="skel skel-avatar" />
            <span class="skel skel-name" />
          </div>
          <span class="skel skel-pill" />
        </div>
      </div>
    </li>
  </ul>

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

  <div v-else class="empty-box" role="status">
    <v-icon :icon="mdiMagnify" size="28" color="muted" aria-hidden="true" />
    <p class="empty-text">{{ emptyText }}</p>
    <v-btn
      v-if="hasFilters"
      variant="flat"
      color="primary-soft"
      size="small"
      class="clear-btn"
      @click="emit('clear-filters')"
    >
      条件をすべてクリア
    </v-btn>
  </div>
</template>

<script setup lang="ts">
import { mdiMagnify } from "@mdi/js";

import type { QuestionSummary } from "@/types/question";

import QuestionCard from "./QuestionCard.vue";

withDefaults(
  defineProps<{
    questions: QuestionSummary[];
    isLoading: boolean;
    errorMessage: string;
    hasFilters?: boolean;
    emptyText?: string;
  }>(),
  { emptyText: "条件に一致する質問がありません。" },
);

const emit = defineEmits<{
  retry: [];
  "clear-filters": [];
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
}

.question-item {
  min-width: 0;
}

.skeleton-card {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  height: 168px;
  padding: 12px;
  border-left: 8px solid var(--border);
  border-radius: 8px;
  background-color: var(--surface);
}

.skeleton-badges {
  justify-content: space-between;
}

.skeleton-badges,
.skeleton-author {
  display: flex;
  align-items: center;
  gap: 6px;
}

.skeleton-title {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.skeleton-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.skel {
  display: inline-block;
  border-radius: var(--radius-sm);
  background-color: var(--subtle);
  animation: pulse 1.4s ease-in-out infinite;
}

.skel-badge-sm {
  width: 48px;
  height: 20px;
}

.skel-badge-md {
  width: 56px;
  height: 20px;
}

.skel-badge-lg {
  width: 72px;
  height: 20px;
}

.skel-line-long {
  width: 92%;
  height: 18px;
}

.skel-line-short {
  width: 58%;
  height: 18px;
}

.skel-avatar {
  width: 20px;
  height: 20px;
  border-radius: 9999px;
}

.skel-name {
  width: 112px;
  height: 16px;
}

.skel-pill {
  width: 56px;
  height: 24px;
  border-radius: 9999px;
}

@keyframes pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.55;
  }
}

.empty-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 148px;
  padding: 32px 24px;
  border-radius: var(--radius-md);
  background-color: var(--surface);
}

.empty-text {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  color: var(--text-secondary);
}

.clear-btn {
  font-weight: 700;
}
</style>
