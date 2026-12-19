<template>
  <QuestionLayout>
    <h1 class="page-title">気になる質問</h1>

    <QuestionList
      :questions="questions"
      :is-loading="isLoading"
      :error-message="errorMessage"
      empty-text="「気になる」を付けた質問はまだありません。"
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
import { ref } from "vue";

import PaginationBar from "@/components/common/PaginationBar.vue";
import QuestionLayout from "@/components/layout/QuestionLayout.vue";
import QuestionList from "@/components/question/list/QuestionList.vue";
import { setInterestUnread } from "@/composables/useInterestUnread";
import { useQuestionPages } from "@/composables/useQuestions";
import { useScrollRestoration } from "@/composables/useScrollRestoration";
import { getMyInterests } from "@/lib/api";
import { DEFAULT_QUESTION_PAGE_SIZE } from "@/lib/question";

// 「気になる」を外した質問も、付け直せるよう取り直すまでは一覧に残す。
const {
  page,
  questions,
  totalQuestions,
  isLoading,
  errorMessage,
  showInterestError,
  reload,
  toggleInterest,
} = useQuestionPages(ref(null), async (_, requestedPage, signal) => {
  const result = await getMyInterests(
    { page: requestedPage, pageSize: DEFAULT_QUESTION_PAGE_SIZE },
    signal,
  );
  if (!signal.aborted) setInterestUnread(result.totalUnreadCount);
  return result;
});
useScrollRestoration(isLoading);
</script>

<style scoped>
.page-title {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
  line-height: 28px;
}
</style>
