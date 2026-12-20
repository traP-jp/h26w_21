<template>
  <QuestionLayout detail :category="question?.category">
    <v-alert v-if="errorMessage" type="error" variant="tonal" class="load-error">
      <div class="error-row">
        <span>{{ errorMessage }}</span>
        <v-btn variant="outlined" height="36" color="error" @click="reload">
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
          <template v-for="(answer, index) in question.answers" :key="answer.id">
            <QuestionClosedDivider
              v-if="index === closedDividerIndex && question.closedAt"
              :closed-at="question.closedAt"
            />
            <QuestionPost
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
          </template>
          <QuestionClosedDivider
            v-if="closedDividerIndex === question.answers.length && question.closedAt"
            :closed-at="question.closedAt"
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
import { computed, ref, watch } from "vue";
import { useRoute } from "vue-router";

import QuestionLayout from "@/components/layout/QuestionLayout.vue";
import PostEditor from "@/components/post/PostEditor.vue";
import QuestionClosedDivider from "@/components/question/detail/QuestionClosedDivider.vue";
import QuestionCloseDialog from "@/components/question/detail/QuestionCloseDialog.vue";
import QuestionPost from "@/components/question/detail/QuestionPost.vue";
import { useQuestionDetail } from "@/composables/useQuestionDetail";
import { useScrollRestoration } from "@/composables/useScrollRestoration";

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

// 閉じた時点より前に投稿された回答の数。区切り線をこの位置（その数の回答の後ろ）に入れる。
// 手動で閉じるときのお礼は閉じる直前に投稿されるため、お礼の回答の直後に区切り線が入る。
const closedDividerIndex = computed(() => {
  const current = question.value;
  if (!current?.closedAt) return undefined;
  const closedAt = Date.parse(current.closedAt);
  return current.answers.filter((answer) => Date.parse(answer.createdAt) <= closedAt).length;
});

async function confirmClose(thanks: string) {
  const ok = await close(thanks);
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
  border-radius: 8px;
  background-color: var(--surface);
}

/* 区切り線と重ならないよう、直前の回答の下線を消す。 */
.answers-thread :deep(.post:has(+ .closed-divider)) {
  border-bottom: none;
}

.answer-form,
.empty {
  border-radius: 8px;
  background-color: var(--surface);
  padding: 24px 28px;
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
