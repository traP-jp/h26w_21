<template>
  <QuestionLayout :category="category" :tag="tag" :author="author">
    <h1 class="d-sr-only">質問一覧</h1>
    <QuestionToolbar :tab="tab" v-model:sort="sortBy" @update:tab="setTab" />

    <SearchSummaryBar
      v-if="hasAnyCondition"
      :tab="tab"
      :total="totalQuestions"
      :full-text="fullText"
      :category="category"
      :tag="tag"
      :author="author"
      @remove="removeFilter"
      @clear-all="clearAllFilters"
    />

    <QuestionList
      :questions="questions"
      :is-loading="isLoading"
      :error-message="errorMessage"
      :has-filters="hasAnyCondition"
      @retry="reload"
      @clear-filters="clearAllFilters"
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

import PaginationBar from "@/components/common/PaginationBar.vue";
import QuestionLayout from "@/components/layout/QuestionLayout.vue";
import QuestionList from "@/components/question/list/QuestionList.vue";
import QuestionToolbar from "@/components/question/list/QuestionToolbar.vue";
import SearchSummaryBar from "@/components/search/SearchSummaryBar.vue";
import { useQuestions } from "@/composables/useQuestions";
import { useScrollRestoration } from "@/composables/useScrollRestoration";
import {
  DEFAULT_QUESTION_PAGE_SIZE,
  QUESTION_SORTS,
  QUESTION_TABS,
  type QuestionTab,
} from "@/lib/question";
import { parseQuestionSearchQuery } from "@/lib/questionRoutes";
import type { QuestionSort } from "@/types/question";

const route = useRoute();
const router = useRouter();

const searchQuery = computed(() => parseQuestionSearchQuery(route.query));
const category = computed(() => searchQuery.value.category);
const tag = computed(() => searchQuery.value.tag);
const author = computed(() => searchQuery.value.author);
const fullText = computed(() => searchQuery.value.fullText);

const tab = computed<QuestionTab>(
  () => QUESTION_TABS.find((item) => item.value === route.query.tab)?.value ?? "all",
);
function setTab(value: QuestionTab) {
  if (value === tab.value) return;
  void router.push({
    name: "home",
    query: { ...route.query, tab: value === "all" ? undefined : value },
  });
}

const sortBy = computed<QuestionSort>({
  get: () => QUESTION_SORTS.find((item) => item.value === route.query.sort)?.value ?? "updated",
  set(value) {
    void router.replace({
      query: { ...route.query, sort: value === "updated" ? undefined : value },
    });
  },
});

const hasSearchFilters = computed(
  () => !!(fullText.value || category.value || tag.value || author.value),
);
const hasAnyCondition = computed(() => hasSearchFilters.value || tab.value !== "all");

function removeFilter(key: "tab" | "fullText" | "category" | "tag" | "author") {
  void router.replace({
    query: { ...route.query, [key]: undefined },
  });
}

function clearAllFilters() {
  void router.replace({
    name: "home",
    query: {
      sort: route.query.sort,
    },
  });
}

const filters = computed(() => ({
  fullText: fullText.value,
  status:
    tab.value === "open" || tab.value === "unanswered"
      ? ("open" as const)
      : tab.value === "closed"
        ? ("closed" as const)
        : undefined,
  unanswered: tab.value === "unanswered" ? true : undefined,
  category: category.value,
  tag: tag.value,
  author: author.value,
  sort: sortBy.value,
}));

const {
  page,
  questions,
  totalQuestions,
  isLoading,
  errorMessage,
  showInterestError,
  reload,
  toggleInterest,
} = useQuestions(filters);
useScrollRestoration(isLoading);
</script>
