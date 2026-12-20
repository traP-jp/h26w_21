<template>
  <article
    :id="answer ? `answer-${post.id}` : undefined"
    class="post"
    :class="[question ? 'is-question' : 'is-answer', { 'is-menu-open': actionMenuOpen }]"
  >
    <QuestionHeading
      v-if="question"
      :question="question"
      :disabled="disabled"
      @toggle-interest="emit('toggle-interest')"
    />

    <header class="post-header">
      <PostAuthor :post="post" />

      <div v-if="answer && (answer.reactions.hearted || isQuestionAuthor)" class="heart-slot">
        <template v-if="answer.reactions.hearted">
          <button
            v-if="isQuestionAuthor"
            type="button"
            class="youtube-heart-btn"
            :disabled="disabled"
            aria-label="ハートを取り消す"
            title="ハートを取り消す"
            @click="emit('toggle-heart')"
          >
            <UserIcon
              v-if="questionAuthor"
              :traq-id="questionAuthor.traqId"
              :size="24"
              class="heart-avatar"
              aria-hidden="true"
            />
            <span class="heart-badge" aria-hidden="true">
              <v-icon :icon="mdiHeart" size="11" color="heart" />
            </span>
          </button>
          <span
            v-else
            class="youtube-heart-badge"
            aria-label="質問者がハートを付けました"
            title="質問者がハートを付けました"
          >
            <UserIcon
              v-if="questionAuthor"
              :traq-id="questionAuthor.traqId"
              :size="24"
              class="heart-avatar"
              aria-hidden="true"
            />
            <span class="heart-badge" aria-hidden="true">
              <v-icon :icon="mdiHeart" size="11" color="heart" />
            </span>
          </span>
        </template>

        <button
          v-else
          type="button"
          class="heart-ghost-btn"
          :disabled="disabled"
          aria-label="ハートを付ける"
          title="ハートを付ける"
          @click="emit('toggle-heart')"
        >
          <v-icon :icon="mdiHeartOutline" size="18" />
        </button>
      </div>
    </header>

    <MarkdownBody :body="post.body" />

    <div v-if="stamps.length > 0 || inlinePickerOpen" class="stamp-list">
      <StampChip
        v-for="stamp in stamps"
        :key="stamp.stampId"
        :stamp="stamp"
        :disabled="disabled"
        @toggle="emit('toggle-stamp', $event)"
      />

      <StampPickerMenu v-model:open="inlinePickerOpen" @select="emit('add-stamp', $event)">
        <template #activator="{ props: pickerProps }">
          <button
            v-bind="pickerProps"
            type="button"
            class="stamp-add-inline"
            :disabled="disabled"
            aria-label="スタンプを追加"
            title="スタンプを追加"
          >
            <v-icon :icon="mdiEmoticonPlusOutline" size="16" />
          </button>
        </template>
      </StampPickerMenu>
    </div>

    <HoverActionBar
      class="post-actions"
      :can-stamp="!!answer || !!question?.stamps"
      :kind="question ? 'question' : 'answer'"
      :can-edit="post.permissions.isAuthor"
      :disabled="disabled"
      :tags="question?.tags"
      :on-save-tags="saveTags"
      :on-copy-link="handleCopyLink"
      :on-copy-markdown="onCopyMarkdown ? handleCopyMarkdown : undefined"
      @edit="editing = true"
      @select-stamp="emit('add-stamp', $event)"
      @menu-open="actionMenuOpen = $event"
    />

    <PostEditDialog
      v-if="post.permissions.isAuthor"
      v-model="editing"
      :title="editLabel"
      :post="post"
      :disabled="disabled"
      @saved="emit('saved', $event)"
    />
  </article>
</template>

<script setup lang="ts">
import { mdiEmoticonPlusOutline, mdiHeart, mdiHeartOutline } from "@mdi/js";
import { computed, ref } from "vue";

import MarkdownBody from "@/components/common/MarkdownBody.vue";
import PostAuthor from "@/components/post/PostAuthor.vue";
import PostEditDialog from "@/components/post/PostEditDialog.vue";
import StampChip from "@/components/reaction/StampChip.vue";
import StampPickerMenu from "@/components/reaction/StampPickerMenu.vue";
import UserIcon from "@/components/user/UserIcon.vue";
import type { AnswerDetail, MemberProfile, QuestionDetail, SavedPost } from "@/types/question";

import HoverActionBar from "./HoverActionBar.vue";
import QuestionHeading from "./QuestionHeading.vue";

const props = defineProps<{
  post: QuestionDetail | AnswerDetail;
  disabled: boolean;
  questionAuthor?: MemberProfile;
  isQuestionAuthor?: boolean;
  saveTags?: (tags: string[]) => Promise<void>;
  onCopyLink?: (hash?: string) => Promise<boolean>;
  onCopyMarkdown?: (body: string) => Promise<boolean>;
}>();

const emit = defineEmits<{
  saved: [post: SavedPost];
  "toggle-interest": [];
  "toggle-heart": [];
  "add-stamp": [stampId: string];
  "toggle-stamp": [stampId: string];
}>();

const question = computed(() => ("title" in props.post ? props.post : undefined));
const answer = computed(() => ("questionId" in props.post ? props.post : undefined));
const stamps = computed(() =>
  "title" in props.post ? (props.post.stamps ?? []) : props.post.reactions.stamps,
);
const editLabel = computed(() => (question.value ? "質問を編集" : "回答を編集"));
const editing = ref(false);
const actionMenuOpen = ref(false);
const inlinePickerOpen = ref(false);

function handleCopyLink() {
  return (
    props.onCopyLink?.(answer.value ? `answer-${props.post.id}` : undefined) ??
    Promise.resolve(false)
  );
}

function handleCopyMarkdown() {
  return props.onCopyMarkdown?.(props.post.body) ?? Promise.resolve(false);
}
</script>

<style scoped>
.post {
  --pad-x: 28px;
  --pad-y: 18px;
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: var(--pad-y) var(--pad-x);
  transition: background-color 0.12s ease;
}

.post.is-question {
  --pad-y: 24px;
  border-radius: 8px;
  background-color: var(--surface);
}

.post.is-answer:not(:last-child) {
  border-bottom: 1px solid var(--border);
}

.post-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.heart-slot {
  display: flex;
  flex-shrink: 0;
  align-items: center;
}

.youtube-heart-btn,
.youtube-heart-badge {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  background: transparent;
}

.youtube-heart-btn {
  cursor: pointer;
}

.heart-avatar {
  font-size: 11px;
  font-weight: 700;
  color: var(--text);
  user-select: none;
}

.heart-badge {
  position: absolute;
  right: 0;
  bottom: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  border-radius: 9999px;
  background-color: var(--surface);
}

.heart-ghost-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: 9999px;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}

.heart-ghost-btn:hover:not(:disabled) {
  color: var(--heart);
  background-color: rgba(225, 29, 72, 0.08);
}

.stamp-list {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.stamp-add-inline {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: 9999px;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}

.stamp-add-inline:hover:not(:disabled) {
  background-color: var(--subtle);
  color: var(--text-secondary);
}

/* 投稿の右下に重ね、スタンプがない投稿でも下に余白を作らない。 */
.post-actions {
  position: absolute;
  right: var(--pad-x);
  bottom: calc(var(--pad-y) - 1px);
  z-index: 1;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.12s ease;
}

/*
 * タッチ端末でもタップした投稿に :hover が残るため、ホバーだけで表示を切り替える。
 * キーボード操作ではフォーカスの枠が出ているときに限って表示し、二重表示を避ける。
 */
.post:is(:hover, :has(:focus-visible), .is-menu-open) .post-actions {
  opacity: 1;
  pointer-events: auto;
}

/* 質問本文はページの主役で常に見えているため、ホバーで背景を変えない。 */
.post:not(.is-question):is(:hover, .is-menu-open) {
  background-color: var(--surface-hover);
}

/* 回答一覧の外枠ははみ出しを切らないため、端の回答で角丸を付ける。 */
.post.is-answer:first-child {
  border-top-left-radius: 8px;
  border-top-right-radius: 8px;
}

.post.is-answer:last-child {
  border-bottom-left-radius: 8px;
  border-bottom-right-radius: 8px;
}

@media (max-width: 599.98px) {
  .post {
    --pad-x: 16px;
  }

  .post.is-question {
    --pad-y: 18px;
  }

  .post.is-answer {
    --pad-y: 16px;
  }
}
</style>
