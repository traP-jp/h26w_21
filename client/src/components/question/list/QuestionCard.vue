<template>
  <article
    class="card"
    :class="{ 'is-closed': question.status === 'closed', 'has-unread': question.unreadCount > 0 }"
    @click="navigateToDetail"
  >
    <div class="card-header">
      <span class="category" :style="{ color: category.textColor }">
        <v-icon :icon="category.icon" size="16" aria-hidden="true" />
        {{ category.label }}
      </span>
      <!-- 未読の回答は、解決済みかどうかより優先して知らせる。 -->
      <span v-if="question.unreadCount > 0" class="answer-count is-unread">
        <v-icon :icon="mdiForum" size="16" aria-hidden="true" />
        <span class="d-sr-only">未読の回答</span>
        +{{ question.unreadCount }}
        <span class="d-sr-only">件</span>
      </span>
      <span v-else-if="question.status === 'closed'" class="resolved-badge">
        <v-icon :icon="mdiCheck" size="16" aria-hidden="true" />
        <span class="d-sr-only">解決済み、回答数</span>
        {{ question.answerCount }}
        <span class="d-sr-only">件</span>
      </span>
      <span v-else class="answer-count" :class="{ 'is-zero': question.answerCount === 0 }">
        <v-icon :icon="mdiForum" size="16" aria-hidden="true" />
        <span class="d-sr-only">回答数</span>
        {{ question.answerCount }}
        <span class="d-sr-only">件</span>
      </span>
    </div>

    <h2 class="card-title">
      <RouterLink :to="detailLocation" class="card-title-link" @click.stop>
        {{ question.title }}
      </RouterLink>
    </h2>

    <p class="body-preview">{{ preview }}</p>
    <div v-if="question.tags.length" class="card-tags">
      <QuestionTags :tags="question.tags" :max-tags="3" />
    </div>
    <div class="card-footer" :class="{ 'with-stamps': stamps.length }">
      <div class="author-meta">
        <UserIcon
          :traq-id="question.author.traqId"
          :size="20"
          class="mini-avatar"
          aria-hidden="true"
        />
        <span class="author">@{{ question.author.traqId }}</span>
        <span class="dot" aria-hidden="true">・</span>
        <time :datetime="question.lastActivityAt" class="activity-time">
          {{ activityTime }}
        </time>
      </div>

      <div v-if="stamps.length" class="card-stamps">
        <StampChip
          v-for="stamp in stamps.slice(0, 3)"
          :key="stamp.stampId"
          :stamp="stamp"
          :disabled="updatingStamp"
          @toggle="toggleStamp"
        />
        <small v-if="stamps.length > 3">+{{ stamps.length - 3 }}</small>
      </div>
      <span v-if="stampError" role="alert">スタンプの更新に失敗しました。</span>
      <QuestionInterestButton
        :question="question"
        compact
        class="interest"
        @toggle="emit('toggle-interest', question.id)"
      />
    </div>
  </article>
</template>

<script setup lang="ts">
import { mdiCheck, mdiForum } from "@mdi/js";
import { computed, ref, watch } from "vue";
import { RouterLink, useRouter } from "vue-router";

import QuestionInterestButton from "@/components/question/QuestionInterestButton.vue";
import StampChip from "@/components/reaction/StampChip.vue";
import QuestionTags from "@/components/tag/QuestionTags.vue";
import UserIcon from "@/components/user/UserIcon.vue";
import { setQuestionStamp } from "@/lib/api";
import { formatRelativeOrDate } from "@/lib/post";
import { bodyPreview, categoryInfo } from "@/lib/question";
import { rememberStamp } from "@/lib/stamps";
import type { QuestionSummary, StampReaction } from "@/types/question";

const props = defineProps<{
  question: QuestionSummary;
}>();

const emit = defineEmits<{
  "toggle-interest": [questionId: number];
}>();

const preview = computed(() => bodyPreview(props.question.body));
// スタンプを押したあとは、一覧を取り直すまで API が返した最新の状態を表示する。
const updatedStamps = ref<StampReaction[]>();
const stamps = computed(() => updatedStamps.value ?? props.question.stamps);
const updatingStamp = ref(false);
const stampError = ref(false);

async function toggleStamp(stampId: string) {
  const stamp = stamps.value.find((s) => s.stampId === stampId);
  if (!stamp || updatingStamp.value) return;
  const id = props.question.id;
  const add = !stamp.stamped;
  updatingStamp.value = true;
  stampError.value = false;
  try {
    const updated = await setQuestionStamp(id, stampId, add);
    if (props.question.id === id) updatedStamps.value = updated.stamps;
    if (add) rememberStamp(stampId);
  } catch {
    if (props.question.id === id) stampError.value = true;
  } finally {
    updatingStamp.value = false;
  }
}

watch([() => props.question.id, () => props.question.updatedAt], () => {
  updatedStamps.value = undefined;
  stampError.value = false;
});
const category = computed(() => categoryInfo(props.question.category));
const router = useRouter();
const detailLocation = computed(() => ({
  name: "question-detail" as const,
  params: { id: props.question.id },
}));
const activityTime = computed(() => formatRelativeOrDate(props.question.lastActivityAt));

function navigateToDetail(event: MouseEvent) {
  if (window.getSelection()?.toString()) return;
  if (event.target instanceof Element && event.target.closest("a, button")) return;
  void router.push(detailLocation.value);
}
</script>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  height: 100%;
  padding: 12px;
  border-left: 8px solid var(--primary);
  border-radius: 8px;
  background-color: var(--surface);
  cursor: pointer;
  transition: box-shadow 0.15s ease;
}

.card:hover {
  box-shadow: 0 2px 12px rgba(16, 24, 40, 0.06);
}

/* クローズ済みは背景と解決済みバッジを残したまま、中身と左線を薄くして区別する。 */
.card.is-closed {
  border-left-color: color-mix(in srgb, var(--primary) 50%, transparent);
}

.card.is-closed > :not(.card-header),
.card.is-closed .category {
  opacity: 0.5;
}

/* 未読は、同じく赤い回答数 0 件のバッジと見分けられるよう枠線でも示す。
   border だと幅が変わるため、内側に outline を引く。 */
.card.has-unread {
  outline: 1px solid var(--primary);
  outline-offset: -1px;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.category {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  font-size: 11px;
  font-weight: 500;
  line-height: 16px;
}

.answer-count {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 9999px;
  background-color: var(--answer-count);
  font-size: 12px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  line-height: 16px;
  color: var(--on-answer-count);
}

.resolved-badge {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 9999px;
  background-color: var(--resolved);
  font-size: 12px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  line-height: 16px;
  color: var(--on-resolved);
}

.answer-count.is-unread {
  background-color: var(--primary);
  color: rgb(var(--v-theme-on-primary));
}

.answer-count.is-zero {
  background-color: var(--answer-count-zero);
  color: var(--on-answer-count-zero);
}

.card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  line-height: 18px;
  overflow-wrap: anywhere;
  text-wrap: pretty;
}

.card-title-link {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  color: var(--text);
  text-decoration: none;
  transition: color 0.15s ease;
}

.card:hover .card-title-link {
  color: var(--primary-text);
}

.body-preview {
  min-height: 14px;
  margin: 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-size: 12px;
  line-height: 14px;
  color: var(--text-muted);
}

.card-tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
}

.card-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: auto;
  padding-top: 4px;
}

.with-stamps .author-meta {
  flex-basis: 100%;
}

.author-meta {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  font-family: var(--font-byline);
  font-size: 12px;
  font-weight: 500;
  line-height: 16px;
  color: var(--text-muted);
}

.mini-avatar {
  flex-shrink: 0;
  font-size: 10px;
  font-weight: 700;
  color: var(--text);
}

.author {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dot,
.activity-time {
  flex-shrink: 0;
}

.card-stamps {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--text-secondary);
}

.interest {
  margin-left: auto;
}
</style>
