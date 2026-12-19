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
    <v-icon
      :icon="question.interested ? mdiStar : mdiStarOutline"
      :size="compact ? 20 : 15"
      :color="question.interested ? 'star' : 'muted'"
    />
    <span v-if="!compact" class="label">気になる</span>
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

.interest-button:hover:not(:disabled) {
  background-color: var(--border);
}

.interest-button.is-active {
  background-color: var(--primary-soft);
  color: var(--primary);
}

.interest-button.compact {
  min-width: 0;
  padding-inline: 2px;
  background-color: transparent;
}

.interest-button.compact:hover:not(:disabled) {
  background-color: var(--subtle);
}

.interest-button.compact.is-active {
  background-color: transparent;
  color: var(--text-secondary);
}

.interest-button:not(.compact) {
  height: 30px;
  padding-inline: 10px;
  gap: 5px;
  white-space: nowrap;
}

.label {
  letter-spacing: -0.05em;
}

.count {
  min-width: 2ch;
  text-align: center;
}
</style>
