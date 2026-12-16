<template>
  <article
    :id="answer ? `answer-${post.id}` : undefined"
    class="post"
    :class="[
      question ? 'is-question' : 'is-answer',
      { 'has-stamps': stamps.length > 0, 'is-menu-open': actionMenuOpen },
    ]"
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

    <div class="post-footer" :class="{ 'is-empty': stamps.length === 0 }">
      <div v-if="stamps.length > 0" class="stamp-list">
        <button
          v-for="stamp in stamps"
          :key="stamp.stampId"
          type="button"
          class="stamp-chip"
          :class="{ 'is-mine': stamp.stamped }"
          :disabled="disabled"
          :aria-pressed="stamp.stamped"
          :title="`:${findStampMeta(stamp.stampId).name}:`"
          @click="emit('toggle-stamp', stamp.stampId)"
        >
          <span class="stamp-emoji" aria-hidden="true">{{
            findStampMeta(stamp.stampId).emoji
          }}</span>
          <span class="stamp-count">{{ stamp.count }}</span>
        </button>

        <StampPickerMenu v-if="answer" @select="emit('toggle-stamp', $event)">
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
        :class="stamps.length > 0 ? 'hover-bar-inline' : 'hover-bar-floating'"
        :kind="question ? 'question' : 'answer'"
        :can-edit="post.permissions.isAuthor"
        :disabled="disabled"
        :tags="question?.tags"
        :on-save-tags="saveTags"
        :on-copy-link="handleCopyLink"
        @edit="editing = true"
        @select-stamp="emit('toggle-stamp', $event)"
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
import { mdiEmoticonPlusOutline, mdiHeart, mdiHeartOutline } from "@mdi/js";
import { computed, ref } from "vue";

import { findStampMeta } from "../lib/stamps";
import type { AnswerDetail, MemberProfile, QuestionDetail, SavedPost } from "../types/question";
import HoverActionBar from "./HoverActionBar.vue";
import MarkdownBody from "./MarkdownBody.vue";
import PostAuthor from "./PostAuthor.vue";
import PostEditDialog from "./PostEditDialog.vue";
import QuestionHeading from "./QuestionHeading.vue";
import StampPickerMenu from "./StampPickerMenu.vue";

const props = defineProps<{
  post: QuestionDetail | AnswerDetail;
  disabled: boolean;
  questionAuthor?: MemberProfile;
  isQuestionAuthor?: boolean;
  saveTags?: (tags: string[]) => Promise<void>;
  onCopyLink?: (hash?: string) => Promise<boolean>;
}>();

const emit = defineEmits<{
  saved: [post: SavedPost];
  "toggle-interest": [];
  "toggle-heart": [];
  "toggle-stamp": [stampId: string];
}>();

const question = computed(() => ("title" in props.post ? props.post : undefined));
const answer = computed(() => ("questionId" in props.post ? props.post : undefined));
const stamps = computed(() => answer.value?.reactions.stamps ?? []);
const questionAuthorInitial = computed(() =>
  (props.questionAuthor?.traqId ?? "Q").slice(0, 1).toUpperCase(),
);
const editLabel = computed(() => (question.value ? "質問を編集" : "回答を編集"));
const editing = ref(false);
const actionMenuOpen = ref(false);

function handleCopyLink() {
  return (
    props.onCopyLink?.(answer.value ? `answer-${props.post.id}` : undefined) ??
    Promise.resolve(false)
  );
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

.post-footer.is-empty {
  display: contents;
}

.stamp-list {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.stamp-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 26px;
  padding-inline: 8px;
  border: 0;
  border-radius: 9999px;
  background-color: var(--subtle);
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
  cursor: pointer;
  transition:
    background-color 0.12s ease,
    color 0.12s ease;
}

.stamp-chip:hover:not(:disabled) {
  background-color: var(--border);
}

.stamp-chip.is-mine {
  background-color: var(--primary-soft);
  color: var(--primary);
}

.stamp-emoji {
  font-size: 14px;
  line-height: 1;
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

.hover-bar-floating {
  position: absolute;
  right: 24px;
  bottom: 14px;
}

.hover-bar-inline,
.hover-bar-floating {
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.12s ease;
}

@media (hover: hover) {
  .post.is-answer:hover,
  .post.is-answer.is-menu-open {
    background-color: var(--surface-hover);
  }

  .post:hover .hover-bar-inline,
  .post:hover .hover-bar-floating,
  .post:focus-within .hover-bar-inline,
  .post:focus-within .hover-bar-floating,
  .post.is-menu-open .hover-bar-inline,
  .post.is-menu-open .hover-bar-floating {
    opacity: 1;
    pointer-events: auto;
  }
}

@media (hover: none) {
  .post:not(.has-stamps) {
    padding-bottom: 48px;
  }

  .hover-bar-inline,
  .hover-bar-floating {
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

  .hover-bar-floating {
    right: 16px;
    bottom: 12px;
  }
}
</style>
