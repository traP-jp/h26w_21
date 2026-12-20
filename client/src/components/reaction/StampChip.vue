<template>
  <button
    type="button"
    class="stamp-chip"
    :class="{ 'is-mine': stamp.stamped }"
    :disabled="disabled"
    :aria-pressed="stamp.stamped"
    :aria-label="`:${stampName(stamp.stampId)}: 合計${stamp.count}回`"
    @click.stop="emit('toggle', stamp.stampId)"
  >
    <StampImage :id="stamp.stampId" :size="16" />
    <span class="stamp-count">{{ stamp.count }}</span>
    <ReactionPreview :reaction="stamp" />
  </button>
</template>

<script setup lang="ts">
import { onMounted } from "vue";

import { loadCatalog, stampName } from "@/lib/stamps";
import type { StampReaction } from "@/types/question";

import ReactionPreview from "./ReactionPreview.vue";
import StampImage from "./StampImage.vue";

defineProps<{ stamp: StampReaction; disabled?: boolean }>();
const emit = defineEmits<{ toggle: [stampId: string] }>();

onMounted(() => {
  void loadCatalog().catch(() => undefined);
});
</script>

<style scoped>
.stamp-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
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
.stamp-chip.is-mine {
  background-color: var(--primary-soft);
  color: var(--primary-text);
}
.stamp-chip:hover:not(:disabled) {
  background-color: var(--border);
}
</style>
