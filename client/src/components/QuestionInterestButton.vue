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
      :size="compact ? 14 : 15"
      :color="question.interested ? 'primary' : 'muted'"
    />
    <span v-if="!compact">気になる</span>
    <span class="count">{{ question.interestCount }}</span>
    <v-tooltip activator="parent" location="top" :open-delay="250" :open-on-click="false">
      <div class="preview">
        <span>{{ question.interestCount }}人が気になる</span>
        <span v-for="member in members" :key="member.traqId" class="member">
          <v-avatar size="20" color="primary-soft">{{ member.traqId[0]?.toUpperCase() }}</v-avatar>
          @{{ member.traqId }}
        </span>
        <span v-if="members.length && remaining > 0">ほか{{ remaining }}人</span>
      </div>
    </v-tooltip>
  </button>
</template>
<script setup lang="ts">
import { mdiStar, mdiStarOutline } from "@mdi/js";
import { computed } from "vue";

import { useMe } from "../composables/useMe";
import type { QuestionSummary } from "../types/question";

const props = defineProps<{
  question: Pick<QuestionSummary, "interested" | "interestCount" | "interestPreview">;
  compact?: boolean;
  disabled?: boolean;
}>();
const emit = defineEmits<{ toggle: [] }>();
const { me } = useMe();
const members = computed(() => {
  const { interested, interestCount, interestPreview = [] } = props.question;
  const others = interestPreview.filter((member) => member.traqId !== me.value?.traqId);
  return (interested && me.value ? [me.value, ...others] : others).slice(
    0,
    Math.min(interestCount, 5),
  );
});
const remaining = computed(() => props.question.interestCount - members.value.length);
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

.interest-button:not(.compact) {
  height: 30px;
  padding-inline: 10px;
  gap: 5px;
  white-space: nowrap;
}
.count {
  min-width: 2ch;
  text-align: center;
}
.preview,
.member {
  display: flex;
  gap: 5px;
}
.preview {
  flex-direction: column;
}
.member {
  align-items: center;
  overflow-wrap: anywhere;
}
</style>
