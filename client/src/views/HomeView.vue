<template>
  <QuestionLayout :category="category" :tag="tag" :author="author">
    <h1 class="d-sr-only">質問一覧</h1>
    <QuestionToolbar
      :tab="tab"
      :has-search-text="!!searchText"
      v-model:mode="mode"
      v-model:sort="sortBy"
      @update:tab="setTab"
    />

    <SearchSummaryBar
      v-if="hasAnyCondition"
      :tab="tab"
      :total="isLoading || errorMessage ? undefined : totalQuestions"
      :query="searchText"
      :mode="mode"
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
import { DEFAULT_QUESTION_PAGE_SIZE, QUESTION_TABS, type QuestionTab } from "@/lib/question";
import { parseQuestionSearchQuery, updateQuestionSearch } from "@/lib/questionRoutes";
import type { QuestionSort, SearchMode } from "@/types/question";

const route = useRoute();
const router = useRouter();

const searchQuery = computed(() => parseQuestionSearchQuery(route.query));
const category = computed(() => searchQuery.value.category);
const tag = computed(() => searchQuery.value.tag);
const author = computed(() => searchQuery.value.author);
const searchText = computed(() => searchQuery.value.query);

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

const mode = computed<SearchMode>({
  get: () => searchQuery.value.mode,
  set: (value) => router.replace({ query: updateQuestionSearch(route.query, { mode: value }) }),
});
const sortBy = computed<QuestionSort>({
  get: () => searchQuery.value.sort,
  set: (value) => router.replace({ query: updateQuestionSearch(route.query, { sort: value }) }),
});

const hasSearchFilters = computed(
  () => !!(searchText.value || category.value || tag.value || author.value),
);
const hasAnyCondition = computed(() => hasSearchFilters.value || tab.value !== "all");

function removeFilter(key: "tab" | "query" | "category" | "tag" | "author") {
  const query =
    key === "query"
      ? updateQuestionSearch(route.query, { query: "" })
      : { ...route.query, [key]: undefined };
  void router.replace({ query });
}

function clearAllFilters() {
  void router.replace({
    name: "home",
    // 検索語を消すと関連度順は選べず、最終更新順が既定に戻る。
    query: {
      sort: sortBy.value === "relevance" || sortBy.value === "updated" ? undefined : sortBy.value,
    },
  });
}

const filters = computed(() => ({
  query: searchText.value,
  mode: mode.value,
  status:
    tab.value === "open" || tab.value === "unanswered"
      ? ("open" as const)
      : tab.value === "closed"
        ? ("closed" as const)
        : undefined,
  unanswered: tab.value === "unanswered" ? true : undefined,
  category: category.value,
  // API は複数タグの AND 検索に対応しているが、画面ではまだ 1 つしか選べない（#61）。
  tag: tag.value ? [tag.value] : undefined,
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
