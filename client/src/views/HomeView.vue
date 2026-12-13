<template>
  <AppHeader>
    <template #search>
      <SearchField v-model="keywordInput" />
    </template>
  </AppHeader>

  <v-main tag="div">
    <div class="layout">
      <HomeSidebar
        :tab="activeTab"
        v-model:category="categoryFilter"
        :unanswered-count="unansweredCount"
      />

      <main class="main">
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
      </main>
    </div>

    <v-snackbar v-model="showInterestError" color="error" timeout="4000">
      「気になる」の更新に失敗しました。時間をおいて再度お試しください。
    </v-snackbar>
  </v-main>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import AppHeader from "../components/AppHeader.vue";
import HomeSidebar from "../components/HomeSidebar.vue";
import PaginationBar from "../components/PaginationBar.vue";
import QuestionList from "../components/QuestionList.vue";
import QuestionToolbar from "../components/QuestionToolbar.vue";
import SearchField from "../components/SearchField.vue";
import { useQuestions } from "../composables/useQuestions";
import {
  DEFAULT_QUESTION_PAGE_SIZE,
  isQuestionTab,
  type QuestionCategoryFilter,
  type QuestionLevelFilter,
  type QuestionSort,
  type QuestionStatusFilter,
  type QuestionTab,
} from "../lib/question";

const SEARCH_DEBOUNCE_MS = 300;
const route = useRoute();
const router = useRouter();
const activeTab = computed(() => (isQuestionTab(route.query.tab) ? route.query.tab : "timeline"));

function setTab(tab: QuestionTab) {
  if (tab !== activeTab.value) {
    void router.push({ name: "home", query: tab === "timeline" ? {} : { tab } });
  }
}

const keywordInput = ref("");
const appliedKeyword = ref("");
watch(keywordInput, (keyword, _, onCleanup) => {
  const timer = setTimeout(() => {
    appliedKeyword.value = keyword.trim();
  }, SEARCH_DEBOUNCE_MS);
  onCleanup(() => clearTimeout(timer));
});

const categoryFilter = ref<QuestionCategoryFilter>("all");
const levelFilter = ref<QuestionLevelFilter>("all");
const statusFilter = ref<QuestionStatusFilter>("all");
const sortBy = ref<QuestionSort>("updated");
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
</script>

<style scoped>
.layout {
  display: grid;
  grid-template-columns: 240px minmax(0, 1fr);
  gap: 24px;
  max-width: 1440px;
  margin: 0 auto;
  padding: 24px 24px 32px;
}

.main {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 100%;
  min-width: 0;
  max-width: 880px;
  margin: 0 auto;
}

@media (max-width: 960px) {
  .layout {
    grid-template-columns: 1fr;
    padding: 16px;
  }
}
</style>
