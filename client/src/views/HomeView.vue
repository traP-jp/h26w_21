<template>
  <QuestionLayout>
    <template #search>
      <form role="search" @submit.prevent="search">
        <SearchField v-model="keywordInput" />
      </form>
    </template>
    <template #sidebar>
      <HomeSidebar
        :tab="activeTab"
        :category="categoryFilter"
        :unanswered-count="unansweredCount"
      />
    </template>
    <h1 class="d-sr-only">質問一覧</h1>
    <QuestionToolbar
      :tab="activeTab"
      v-model:level="levelFilter"
      v-model:status="statusFilter"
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
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import HomeSidebar from "../components/HomeSidebar.vue";
import PaginationBar from "../components/PaginationBar.vue";
import QuestionLayout from "../components/QuestionLayout.vue";
import QuestionList from "../components/QuestionList.vue";
import QuestionToolbar from "../components/QuestionToolbar.vue";
import SearchField from "../components/SearchField.vue";
import { useQuestions } from "../composables/useQuestions";
import { useScrollRestoration } from "../composables/useScrollRestoration";
import {
  DEFAULT_QUESTION_PAGE_SIZE,
  DEFAULT_QUESTION_SORT,
  QUESTION_CATEGORY_FILTERS,
  isQuestionTab,
  type QuestionLevelFilter,
  type QuestionSort,
  type QuestionStatusFilter,
  type QuestionTab,
} from "../lib/question";
import { questionSearchLocation, questionTabLocation } from "../lib/questionRoutes";

const SEARCH_DEBOUNCE_MS = 300;
const route = useRoute();
const router = useRouter();
const activeTab = computed(() => (isQuestionTab(route.query.tab) ? route.query.tab : "timeline"));

function setTab(tab: QuestionTab) {
  if (tab !== activeTab.value) {
    void router.push(questionTabLocation(tab, route.query));
  }
}

const appliedKeyword = computed(() =>
  typeof route.query.keyword === "string" ? route.query.keyword.trim() : "",
);
const keywordInput = ref(appliedKeyword.value);
function search() {
  if (keywordInput.value.trim() !== appliedKeyword.value) {
    void router.replace(questionSearchLocation(keywordInput.value, route.query));
  }
}
watch(appliedKeyword, (keyword) => {
  keywordInput.value = keyword;
});
watch(keywordInput, (keyword, _, onCleanup) => {
  if (keyword.trim() === appliedKeyword.value) return;
  const timer = setTimeout(search, SEARCH_DEBOUNCE_MS);
  onCleanup(() => clearTimeout(timer));
});

const categoryFilter = computed(
  () =>
    QUESTION_CATEGORY_FILTERS.find(({ value }) => value === route.query.category)?.value ?? "all",
);
const levelFilter = ref<QuestionLevelFilter>("all");
const statusFilter = ref<QuestionStatusFilter>("all");
const sortBy = ref<QuestionSort>(DEFAULT_QUESTION_SORT);
const filters = computed(() => ({
  keyword: appliedKeyword.value,
  category: categoryFilter.value,
  tab: activeTab.value,
  level: levelFilter.value,
  status: statusFilter.value,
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
