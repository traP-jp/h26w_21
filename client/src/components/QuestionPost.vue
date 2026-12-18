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
            <span class="heart-avatar" aria-hidden="true">{{ questionAuthorInitial }}</span>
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
            <span class="heart-avatar" aria-hidden="true">{{ questionAuthorInitial }}</span>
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

    <div class="post-footer">
      <div v-if="stamps.length > 0 || inlinePickerOpen" class="stamp-list">
        <div
          v-for="stamp in stamps"
          :key="stamp.stampId"
          class="stamp-group"
          :class="{ 'is-mine': stamp.stamped }"
        >
          <button
            type="button"
            class="stamp-chip"
            :disabled="disabled"
            :aria-label="`:${stampName(stamp.stampId)}: を追加（合計${stamp.count}回、あなたは${stamp.myCount}回）`"
            @click="emit('add-stamp', stamp.stampId)"
          >
            <StampImage :id="stamp.stampId" :size="16" />
            <span class="stamp-count">{{ stamp.count }}</span>
            <ReactionPreview :reaction="stamp" />
          </button>
          <button
            v-if="stamp.stamped"
            type="button"
            class="stamp-remove"
            :disabled="disabled"
            :aria-label="`:${stampName(stamp.stampId)}: の自分の分をすべて取り消す`"
            title="自分の分をすべて取り消す"
            @click="emit('remove-stamp', stamp.stampId)"
          >
            <v-icon :icon="mdiClose" size="14" />
          </button>
        </div>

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
    </div>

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
import { mdiClose, mdiEmoticonPlusOutline, mdiHeart, mdiHeartOutline } from "@mdi/js";
import { computed, ref, watch } from "vue";

import { stampName, loadCatalog } from "../lib/stamps";
import type { AnswerDetail, MemberProfile, QuestionDetail, SavedPost } from "../types/question";
import HoverActionBar from "./HoverActionBar.vue";
import MarkdownBody from "./MarkdownBody.vue";
import PostAuthor from "./PostAuthor.vue";
import PostEditDialog from "./PostEditDialog.vue";
import QuestionHeading from "./QuestionHeading.vue";
import ReactionPreview from "./ReactionPreview.vue";
import StampImage from "./StampImage.vue";
import StampPickerMenu from "./StampPickerMenu.vue";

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
  "remove-stamp": [stampId: string];
}>();

const question = computed(() => ("title" in props.post ? props.post : undefined));
const answer = computed(() => ("questionId" in props.post ? props.post : undefined));
const stamps = computed(() =>
  "title" in props.post ? (props.post.stamps ?? []) : props.post.reactions.stamps,
);
watch(
  () => stamps.value.length,
  (n) => {
    // 一覧の取得に失敗しても、画像と ID を使って取り消せるようにする。
    if (n) void loadCatalog().catch(() => undefined);
  },
  { immediate: true },
);
const questionAuthorInitial = computed(() =>
  (props.questionAuthor?.traqId ?? "Q").slice(0, 1).toUpperCase(),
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
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.post.is-question {
  padding: 26px 28px 24px;
  border: 1px solid var(--border-card);
  border-radius: var(--radius-md);
  background-color: var(--surface);
}

.post.is-answer {
  padding: 18px 28px;
  transition: background-color 0.12s ease;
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
  width: 30px;
  height: 28px;
  padding: 0;
  border: 0;
  background: transparent;
}

.youtube-heart-btn {
  cursor: pointer;
}

.heart-avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 9999px;
  background-color: var(--border);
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
  width: 15px;
  height: 15px;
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

.post-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 12px;
  padding-top: 2px;
}

.stamp-list {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.stamp-group {
  display: inline-flex;
  border-radius: 9999px;
  background-color: var(--subtle);
  color: var(--text-secondary);
  transition:
    background-color 0.12s ease,
    color 0.12s ease;
}

.stamp-group.is-mine {
  background-color: var(--primary-soft);
  color: var(--primary);
}

.stamp-chip,
.stamp-remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  height: 26px;
  padding-inline: 8px;
  border: 0;
  border-radius: inherit;
  background: transparent;
  font-size: 12px;
  font-weight: 600;
  color: inherit;
  cursor: pointer;
  transition: background-color 0.12s ease;
}

.is-mine > .stamp-chip {
  border-radius: 9999px 0 0 9999px;
}

.stamp-remove {
  width: 26px;
  padding: 0;
  border-left: 1px solid var(--border);
  border-radius: 0 9999px 9999px 0;
}

.stamp-group button:hover:not(:disabled) {
  background-color: var(--border);
}

.stamp-add-inline {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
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

.post-actions {
  margin-left: auto;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.12s ease;
}

@media (hover: hover) {
  .post.is-answer:is(:hover, .is-menu-open) {
    background-color: var(--surface-hover);
  }
  .post:is(:hover, :focus-within, .is-menu-open) .post-actions {
    z-index: 1;
    opacity: 1;
    pointer-events: auto;
  }
}
@media (hover: none) {
  .post-actions {
    opacity: 0.78;
    pointer-events: auto;
  }
}

@media (max-width: 599.98px) {
  .post.is-question {
    padding: 18px 16px;
  }

  .post.is-answer {
    padding: 16px;
  }
}
</style>
