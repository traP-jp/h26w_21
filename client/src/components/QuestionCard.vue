<template>
  <article ref="card" class="card" @click="navigateToDetail">
    <QuestionBadges :question="question" :max-tags="3" />

    <h2 class="card-title">
      <RouterLink :to="detailLocation" class="card-title-link" @click.stop>
        {{ question.title }}
      </RouterLink>
    </h2>

    <p class="body-preview">{{ question.bodyPreview ?? preview }}</p>
    <div class="card-footer" :class="{ 'with-stamps': question.stamps?.length }">
      <div class="author-meta">
        <v-avatar size="20" color="border" class="mini-avatar" aria-hidden="true">
          {{ question.author.traqId.slice(0, 1).toUpperCase() }}
        </v-avatar>
        <span class="author">@{{ question.author.traqId }}</span>
        <span class="dot" aria-hidden="true">·</span>
        <time :datetime="question.lastActivityAt" class="activity-time">
          {{ activityTime }}
        </time>
      </div>

      <div v-if="question.stamps?.length" class="card-stamps">
        <span
          v-for="s in question.stamps.slice(0, 3)"
          :key="s.stampId"
          :class="{ 'is-mine': s.stamped }"
          ><StampImage :id="s.stampId" :size="16" />{{ s.count }}</span
        >
        <small v-if="question.stamps.length > 3">+{{ question.stamps.length - 3 }}</small>
      </div>
      <div class="metrics">
        <span class="answer-count">
          <v-icon :icon="mdiCommentOutline" size="14" color="muted" />
          <span class="d-sr-only">回答数</span>
          {{ question.answerCount }}
          <span class="d-sr-only">件</span>
        </span>

        <button
          type="button"
          class="interest-button"
          :class="{ 'is-active': question.interested }"
          :aria-pressed="question.interested"
          aria-label="気になる"
          :aria-describedby="interestCountId"
          @click.stop="emit('toggle-interest', question.id)"
        >
          <v-icon
            :icon="question.interested ? mdiStar : mdiStarOutline"
            size="14"
            :color="question.interested ? 'primary' : 'muted'"
          />
          <span :id="interestCountId">
            {{ question.interestCount }}
            <span class="d-sr-only">件</span>
          </span>
        </button>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { mdiCommentOutline, mdiStar, mdiStarOutline } from "@mdi/js";
import { ref, watch, computed, useId } from "vue";
import { RouterLink, useRouter } from "vue-router";

import { getQuestionDetail } from "../lib/api";
import { formatRelativeOrDate } from "../lib/post";
import { bodyPreview } from "../lib/question";
import type { QuestionSummary } from "../types/question";
import QuestionBadges from "./QuestionBadges.vue";
import StampImage from "./StampImage.vue";

const props = defineProps<{
  question: QuestionSummary;
}>();

const emit = defineEmits<{
  "toggle-interest": [questionId: number];
}>();

const card = ref<HTMLElement>();
const preview = ref("");
// 一覧 API に本文がない場合だけ、画面に入ったカードの詳細を取得する。
watch(
  [card, () => props.question.id, () => props.question.updatedAt, () => props.question.bodyPreview],
  ([element, id, , provided], _, cleanup) => {
    preview.value = "";
    if (!element || provided !== undefined) return;
    const controller = new AbortController();
    const observer = new IntersectionObserver(([entry]) => {
      if (!entry?.isIntersecting || controller.signal.aborted) return;
      observer.disconnect();
      void getQuestionDetail(id, controller.signal)
        .then((detail) => {
          if (!controller.signal.aborted) preview.value = bodyPreview(detail.body);
        })
        .catch(() => {
          /* 詳細を取得できない場合も一覧の操作は維持する。 */
        });
    });
    observer.observe(element);
    cleanup(() => {
      observer.disconnect();
      controller.abort();
    });
  },
);
const router = useRouter();
const interestCountId = useId();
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
  gap: 10px;
  height: 100%;
  min-height: 136px;
  padding: 18px 20px 16px;
  border: 1px solid var(--border-card);
  border-radius: var(--radius-md);
  background-color: var(--surface);
  cursor: pointer;
  transition: box-shadow 0.15s ease;
}

.card:hover {
  box-shadow: 0 2px 12px rgba(16, 24, 40, 0.06);
}

.card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  line-height: 23px;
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
  color: var(--primary);
}

.body-preview {
  min-height: 20px;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 20px;
  margin: 0;
}
.card-stamps {
  flex-wrap: wrap;
}
.card-stamps,
.card-stamps span {
  display: flex;
  gap: 5px;
  align-items: center;
  font-size: 12px;
  color: var(--text-secondary);
}
.card-stamps span {
  padding: 4px 8px;
  border-radius: 16px;
  background: var(--subtle);
}
.card-stamps .is-mine {
  background: var(--primary-soft);
  color: var(--primary);
}
.card-footer.with-stamps {
  flex-wrap: wrap;
}
.with-stamps .author-meta {
  flex-basis: 100%;
}
.card-footer {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-top: 4px;
}

.author-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  font-size: 12px;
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
  font-weight: 500;
  color: var(--text-secondary);
}

.dot,
.activity-time {
  flex-shrink: 0;
}

.metrics {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 10px;
}

.answer-count {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 500;
  color: var(--text-secondary);
}

.interest-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  min-width: 54px;
  height: 26px;
  padding-inline: 9px;
  border: 0;
  border-radius: 9999px;
  background-color: var(--subtle);
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 16px;
  color: var(--text-secondary);
  cursor: pointer;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.interest-button:hover {
  background-color: var(--border);
}

.interest-button.is-active {
  background-color: var(--primary-soft);
  color: var(--primary);
}
</style>
