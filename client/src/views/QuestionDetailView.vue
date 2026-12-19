<template>
  <QuestionLayout detail>
    <nav class="breadcrumbs" aria-label="パンくず">
      <RouterLink to="/">ホーム</RouterLink>
      <template v-if="question">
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
        :disabled="writesDisabled"
        :save-tags="saveTags"
        :on-copy-link="copyPostLink"
        :on-copy-markdown="copyPostMarkdown"
        @saved="onSaved"
        @toggle-interest="toggleInterest"
        @add-stamp="updateStamp(null, $event, 'add')"
        @toggle-stamp="updateStamp(null, $event, 'toggle')"
      />

      <section class="answers" aria-labelledby="answers-heading">
        <h2 id="answers-heading">回答 ({{ question.answers.length }})</h2>

        <div v-if="question.answers.length" class="answers-thread">
          <QuestionPost
            v-for="answer in question.answers"
            :key="answer.id"
            :post="answer"
            :disabled="writesDisabled"
            :question-author="question.author"
            :is-question-author="question.permissions.isAuthor"
            :on-copy-link="copyPostLink"
            :on-copy-markdown="copyPostMarkdown"
            @saved="onSaved"
            @toggle-heart="toggleHeart(answer.id)"
            @add-stamp="updateStamp(answer.id, $event, 'add')"
            @toggle-stamp="updateStamp(answer.id, $event, 'toggle')"
          />
        </div>

        <div v-else class="empty">まだ回答はありません。</div>
      </section>

      <div class="answer-form">
        <PostEditor
          :question-id="question.id"
          :disabled="writesDisabled"
          :can-close="question.permissions.canClose"
          :closing="closing"
          @close="closeDialogOpen = true"
          @saved="onSaved"
        />
      </div>

      <QuestionCloseDialog
        v-model="closeDialogOpen"
        :closing="closing"
        :error="closeError"
        @confirm="confirmClose"
      />
    </template>
  </QuestionLayout>

  <v-snackbar v-model="createdNotice" timeout="3000"> 質問を投稿しました。 </v-snackbar>
  <v-snackbar
    :model-value="!!actionError"
    color="error"
    timeout="4000"
    @update:model-value="!$event && (actionError = '')"
  >
    {{ actionError }}
  </v-snackbar>
</template>

<script setup lang="ts">
import { ref, watch } from "vue";
import { RouterLink, useRoute } from "vue-router";

import QuestionLayout from "@/components/layout/QuestionLayout.vue";
import PostEditor from "@/components/post/PostEditor.vue";
import QuestionCloseDialog from "@/components/question/detail/QuestionCloseDialog.vue";
import QuestionPost from "@/components/question/detail/QuestionPost.vue";
import { useQuestionDetail } from "@/composables/useQuestionDetail";
import { useScrollRestoration } from "@/composables/useScrollRestoration";
import { questionCategoryLocation } from "@/lib/questionRoutes";

const route = useRoute();
const closeDialogOpen = ref(false);
const createdNotice = ref(false);

watch(
  () => route.params.id,
  () => {
    const state = window.history.state as Record<string, unknown> | null;
    if (!state?.questionCreated) return;
    createdNotice.value = true;
    const { questionCreated: _consumed, ...rest } = state;
    window.history.replaceState(rest, "");
  },
  { immediate: true },
);

const {
  question,
  isLoading,
  errorMessage,
  writesDisabled,
  reload,
  onSaved,
  close,
  closing,
  closeError,
  actionError,
  toggleInterest,
  toggleHeart,
  updateStamp,
  saveTags,
} = useQuestionDetail(() => Number(route.params.id));
useScrollRestoration(isLoading);

async function confirmClose() {
  const ok = await close();
  if (ok) closeDialogOpen.value = false;
}

async function copyPostLink(hash?: string): Promise<boolean> {
  const url = new URL(route.path, window.location.origin);
  if (hash) url.hash = hash;
  try {
    await navigator.clipboard.writeText(url.href);
    return true;
  } catch {
    actionError.value = "リンクのコピーに失敗しました。";
    return false;
  }
}

async function copyPostMarkdown(body: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(body);
    return true;
  } catch {
    actionError.value = "Markdown のコピーに失敗しました。";
    return false;
  }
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
  gap: 10px;
}

h2 {
  margin: 0;
  font-size: 15px;
  line-height: 22px;
}

.answers-thread {
  border: 1px solid var(--border-card);
  border-radius: var(--radius-md);
  background-color: var(--surface);
}

.answer-form,
.empty {
  border: 1px solid var(--border-card);
  border-radius: var(--radius-md);
  background-color: var(--surface);
  padding: 22px 28px;
}

.empty {
  color: var(--text-muted);
  font-size: 14px;
  text-align: center;
}

@media (max-width: 599.98px) {
  .answer-form,
  .empty {
    padding: 16px;
  }
}
</style>
