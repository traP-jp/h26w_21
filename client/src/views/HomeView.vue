<template>
  <QuestionLayout :category="category" :tag="tag" :unanswered-count="unansweredCount">
    <QuestionToolbar v-model:sort="sortBy" />

    <QuestionList
      :questions="questions"
      :is-loading="isLoading"
      :error-message="errorMessage"
      @retry="reload"
      @toggle-interest="toggleInterest"
    />

    <PaginationBar
      v-if="!errorMessage"
      v-model:page="page"
      :disabled="isLoading"
      :page-size="DEFAULT_QUESTION_PAGE_SIZE"
      :total="totalQuestions"
    />
  </QuestionLayout>

  <v-snackbar v-model="showInterestError" color="error" timeout="4000">
    「気になる」の更新に失敗しました。時間をおいて再度お試しください。
  </v-snackbar>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute } from "vue-router";

import PaginationBar from "../components/PaginationBar.vue";
import QuestionLayout from "../components/QuestionLayout.vue";
import QuestionList from "../components/QuestionList.vue";
import QuestionToolbar from "../components/QuestionToolbar.vue";
import { useQuestions } from "../composables/useQuestions";
import { useScrollRestoration } from "../composables/useScrollRestoration";
import { DEFAULT_QUESTION_PAGE_SIZE, isCategory, normalizeTag } from "../lib/question";
import type { QuestionSort } from "../types/question";

const route = useRoute();
const category = computed(() =>
  isCategory(route.query.category) ? route.query.category : undefined,
);
const tag = computed(() =>
  typeof route.query.tag === "string" ? normalizeTag(route.query.tag) || undefined : undefined,
);
const sortBy = ref<QuestionSort>("newest");
const filters = computed(() => ({
  category: category.value,
  tag: tag.value,
  sort: sortBy.value,
}));

const {
  page,
  questions,
  totalQuestions,
  unansweredCount,
  isLoading,
  errorMessage,
  showInterestError,
  reload,
  toggleInterest,
} = useQuestions(filters);
useScrollRestoration(isLoading);
</script>
