<template>
  <button
    type="button"
    class="interest-button"
    :class="{ compact, 'is-active': question.interested }"
    :disabled="disabled"
    :aria-pressed="question.interested"
    aria-label="気になる"
    :aria-description="question.interestCount + '件'"
    @click.stop="emit('toggle')"
  >
    <span class="icon-ring">
      <v-icon
        :icon="question.interested ? mdiStar : mdiStarOutline"
        :size="compact ? 20 : 18"
        :color="question.interested ? 'star' : 'muted'"
      />
    </span>
    <span class="count">{{ question.interestCount }}</span>
    <ReactionPreview :reaction="question" />
  </button>
</template>
<script setup lang="ts">
import { mdiStar, mdiStarOutline } from "@mdi/js";

import ReactionPreview from "@/components/reaction/ReactionPreview.vue";
import type { QuestionSummary } from "@/types/question";

defineProps<{
  question: Pick<QuestionSummary, "interested" | "interestCount" | "interestPreview">;
  compact?: boolean;
  disabled?: boolean;
}>();
const emit = defineEmits<{ toggle: [] }>();
</script>
<style scoped>
.interest-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  border: 0;
  background: transparent;
  font-variant-numeric: tabular-nums;
  font-weight: 700;
  color: var(--text-secondary);
  cursor: pointer;
}

.icon-ring {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 9999px;
  transition:
    background-color 0.15s ease,
    border-color 0.15s ease;
}

.count {
  min-width: 2ch;
  text-align: center;
}

/* 一覧のカード向け：星と件数だけを並べる。 */
.interest-button.compact {
  padding: 2px;
  border-radius: 9999px;
  font-size: 12px;
  line-height: 16px;
  transition: background-color 0.15s ease;
}

.interest-button.compact:hover:not(:disabled) {
  background-color: var(--subtle);
}

/* 詳細ページ向け：星を丸い枠で囲み、件数を横に添える。 */
.interest-button:not(.compact) {
  gap: 8px;
  padding: 0;
  font-size: 15px;
  line-height: 20px;
}

.interest-button:not(.compact) .icon-ring {
  width: 36px;
  height: 36px;
  border: 2px solid var(--border-card);
}

.interest-button:not(.compact).is-active .icon-ring {
  border-color: rgb(var(--v-theme-star));
}

.interest-button:not(.compact):hover:not(:disabled) .icon-ring {
  background-color: var(--subtle);
}

.interest-button:disabled {
  cursor: default;
  opacity: 0.6;
}
</style>
