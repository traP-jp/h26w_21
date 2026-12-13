<template>
  <QuestionLayout detail>
    <template #search>
      <form role="search" @submit.prevent="search">
        <SearchField v-model="keyword" />
      </form>
    </template>
    <template #sidebar>
      <HomeSidebar :unanswered-count="unansweredCount" />
    </template>

    <nav class="breadcrumbs" aria-label="パンくず">
      <RouterLink to="/">ホーム</RouterLink>
      <template v-if="question?.category">
        <span aria-hidden="true">/</span>
        <RouterLink :to="questionCategoryLocation(question.category)">
          {{ question.category }}
        </RouterLink>
      </template>
      <span aria-hidden="true">/</span>
      <span aria-current="page">質問 #{{ route.params.id }}</span>
    </nav>

    <v-alert v-if="errorMessage" type="error" variant="tonal" class="load-error">
      <div class="error-row">
        <span>{{ errorMessage }}</span>
        <v-btn variant="outlined" size="small" color="error" @click="reload">
          {{ question ? "再読み込み" : "再試行" }}
        </v-btn>
      </div>
    </v-alert>
    <v-progress-linear
      v-if="isLoading && !question"
      indeterminate
      color="primary"
      aria-label="読み込み中"
    />

    <template v-if="question" :key="question.id">
      <QuestionPost
        :post="question"
        :changing="changingStatus"
        :status-error="statusError"
        @change-status="changeStatus"
        @edit="statusError = ''"
        :disabled="writesDisabled"
        @saved="onSaved"
      />
      <section class="answers" aria-labelledby="answers-heading">
        <h2 id="answers-heading">回答 ({{ question.answers.length }})</h2>
        <QuestionPost
          v-for="answer in question.answers"
          :key="answer.id"
          :post="answer"
          :disabled="writesDisabled"
          @saved="onSaved"
        />
        <v-sheet v-if="!question.answers.length" border class="empty">
          まだ回答はありません。
        </v-sheet>
      </section>
      <v-sheet border class="answer-form">
        <PostEditor :question-id="question.id" :disabled="writesDisabled" @saved="onSaved" />
      </v-sheet>
    </template>
  </QuestionLayout>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";

import HomeSidebar from "../components/HomeSidebar.vue";
import PostEditor from "../components/PostEditor.vue";
import QuestionLayout from "../components/QuestionLayout.vue";
import QuestionPost from "../components/QuestionPost.vue";
import SearchField from "../components/SearchField.vue";
import { useQuestionDetail } from "../composables/useQuestionDetail";
import { useScrollRestoration } from "../composables/useScrollRestoration";
import { questionCategoryLocation, questionSearchLocation } from "../lib/questionRoutes";

const router = useRouter();
const route = useRoute();
const keyword = ref("");
const {
  question,
  unansweredCount,
  isLoading,
  errorMessage,
  writesDisabled,
  reload,
  onSaved,
  changeStatus,
  changingStatus,
  statusError,
} = useQuestionDetail(() => Number(route.params.id));
useScrollRestoration(isLoading);

function search() {
  void router.push(questionSearchLocation(keyword.value));
}
</script>

<style scoped>
.load-error {
  position: sticky;
  top: calc(var(--v-layout-top) + 8px);
  z-index: 1;
  background-color: var(--surface);
}

.error-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.breadcrumbs {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-muted);
  line-height: 18px;
  font-size: 13px;
  font-weight: 500;
}

.breadcrumbs a {
  color: var(--primary);
  text-decoration: none;
}

.breadcrumbs a:hover {
  text-decoration: underline;
}

.breadcrumbs [aria-current] {
  color: var(--text-secondary);
  overflow-wrap: anywhere;
}

.answers {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

h2 {
  margin: 0;
  font-size: 16px;
  line-height: 24px;
}

.answer-form,
.empty {
  padding: 20px;
}

.empty {
  color: var(--text-muted);
  font-size: 14px;
  text-align: center;
}

@media (max-width: 599.98px) {
  .answer-form {
    padding: 16px;
  }
}
</style>
