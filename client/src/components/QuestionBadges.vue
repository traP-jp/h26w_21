<template>
  <div class="badge-row">
    <QuestionBadge v-if="question.status === 'open' && question.answerCount === 0" type="unanswered"
      >未回答</QuestionBadge
    >
    <QuestionBadge v-else :type="question.status">
      {{ QUESTION_STATUS_LABELS[question.status] }}
    </QuestionBadge>

    <QuestionBadge type="category">{{ question.category }}</QuestionBadge>

    <RouterLink
      v-for="tag in visibleTags"
      :key="tag"
      class="tag"
      :to="questionTagLocation(tag, currentHomeQuery)"
      @click.stop
    >
      #{{ tag }}
    </RouterLink>

    <v-menu
      v-if="overflowCount > 0"
      open-on-hover
      :open-on-click="true"
      location="bottom start"
      :offset="6"
    >
      <template #activator="{ props: menuProps }">
        <button
          v-bind="menuProps"
          type="button"
          class="more-tags-trigger"
          :aria-label="`ほか${overflowCount}件のタグを表示`"
          @click.stop
        >
          +{{ overflowCount }}
        </button>
      </template>

      <v-card class="tag-popover" border elevation="6" @click.stop>
        <p class="popover-title">タグ一覧</p>
        <div class="popover-tags">
          <RouterLink
            v-for="tag in question.tags"
            :key="tag"
            class="popover-tag-pill"
            :to="questionTagLocation(tag, currentHomeQuery)"
          >
            #{{ tag }}
          </RouterLink>
        </div>
      </v-card>
    </v-menu>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, useRoute } from "vue-router";

import { QUESTION_STATUS_LABELS } from "../lib/question";
import { questionTagLocation } from "../lib/questionRoutes";
import type { QuestionSummary } from "../types/question";
import QuestionBadge from "./QuestionBadge.vue";

const props = defineProps<{
  question: QuestionSummary;
  maxTags?: number;
}>();

const route = useRoute();
const currentHomeQuery = computed(() => (route.name === "home" ? route.query : undefined));

const visibleTags = computed(() =>
  props.maxTags !== undefined ? props.question.tags.slice(0, props.maxTags) : props.question.tags,
);
const overflowCount = computed(() =>
  props.maxTags !== undefined ? Math.max(0, props.question.tags.length - props.maxTags) : 0,
);
</script>

<style scoped>
.badge-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.tag {
  color: var(--primary);
  font-size: 12px;
  font-weight: 500;
  line-height: 16px;
  overflow-wrap: anywhere;
  text-decoration: none;
}

.tag:hover {
  text-decoration: underline;
}

.more-tags-trigger {
  display: inline-flex;
  align-items: center;
  padding: 2px 7px;
  border: 0;
  border-radius: 9999px;
  background-color: var(--subtle);
  font-size: 11px;
  font-weight: 600;
  line-height: 16px;
  color: var(--text-muted);
  cursor: pointer;
}

.more-tags-trigger:hover {
  background-color: var(--primary-soft);
  color: var(--primary);
}

.tag-popover {
  max-width: 284px;
  padding: 10px 12px;
  border-color: var(--border);
}

.popover-title {
  margin: 0 0 6px;
  font-size: 11px;
  font-weight: 500;
  line-height: 15px;
  color: var(--text-muted);
}

.popover-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.popover-tag-pill {
  display: inline-flex;
  align-items: center;
  padding: 3px 8px;
  border-radius: 9999px;
  background-color: var(--primary-soft);
  font-size: 12px;
  font-weight: 500;
  line-height: 16px;
  color: var(--primary);
  text-decoration: none;
}

.popover-tag-pill:hover {
  text-decoration: underline;
}
</style>
