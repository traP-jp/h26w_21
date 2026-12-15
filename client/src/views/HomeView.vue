<template>
  <QuestionLayout :category="category" :tag="tag" :unanswered-count="unansweredCount">
    <h1 class="d-sr-only">質問一覧</h1>
    <QuestionToolbar
      :tab="tab"
      v-model:status="status"
      v-model:sort="sortBy"
      @update:tab="setTab"
    />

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
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";

import PaginationBar from "../components/PaginationBar.vue";
import QuestionLayout from "../components/QuestionLayout.vue";
import QuestionList from "../components/QuestionList.vue";
import QuestionToolbar from "../components/QuestionToolbar.vue";
import { useQuestions } from "../composables/useQuestions";
import { useScrollRestoration } from "../composables/useScrollRestoration";
import { validPostText } from "../lib/post";
import {
  DEFAULT_QUESTION_PAGE_SIZE,
  isCategory,
  isValidTag,
  MAX_SEARCH_LENGTH,
  normalizeTag,
  QUESTION_SORTS,
  QUESTION_STATUS_FILTERS,
  type QuestionTab,
  type QuestionStatusFilter,
} from "../lib/question";
import type { QuestionSort } from "../types/question";

const route = useRoute();
const category = computed(() =>
  isCategory(route.query.category) ? route.query.category : undefined,
);
const tag = computed(() => {
  if (typeof route.query.tag !== "string") return undefined;
  const normalized = normalizeTag(route.query.tag);
  return isValidTag(normalized) ? normalized : undefined;
});
const fullText = computed(() => {
  if (typeof route.query.fullText !== "string") return undefined;
  const trimmed = route.query.fullText.trim();
  return validPostText(trimmed, MAX_SEARCH_LENGTH) ? trimmed : undefined;
});
const router = useRouter();
const tab = computed<QuestionTab>(() =>
  route.query.tab === "unresolved" ? "unresolved" : "timeline",
);
function setTab(value: QuestionTab) {
  if (value === tab.value) return;
  void router.push({
    name: "home",
    query: { ...route.query, tab: value === "timeline" ? undefined : value, status: undefined },
  });
}
const status = computed<QuestionStatusFilter>({
  get() {
    const value = QUESTION_STATUS_FILTERS.find((item) => item.value === route.query.status)?.value;
    if (tab.value === "unresolved" && (value === "open" || value === "closed")) return "all";
    return value ?? "all";
  },
  set(value) {
    void router.replace({ query: { ...route.query, status: value === "all" ? undefined : value } });
  },
});
const sortBy = computed<QuestionSort>({
  get: () => QUESTION_SORTS.find((item) => item.value === route.query.sort)?.value ?? "updated",
  set(value) {
    void router.replace({
      query: { ...route.query, sort: value === "updated" ? undefined : value },
    });
  },
});
const filters = computed(() => ({
  fullText: fullText.value,
  status:
    tab.value === "unresolved"
      ? ("open" as const)
      : status.value === "closed" || status.value === "open"
        ? status.value
        : undefined,
  unanswered:
    status.value === "unanswered" ? true : status.value === "answered" ? false : undefined,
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
