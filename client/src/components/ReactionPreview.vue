<template>
  <v-tooltip
    v-if="stamp || members.length"
    activator="parent"
    location="top"
    interactive
    content-class="pa-0 bg-transparent"
    :offset="6"
    :open-delay="200"
    :close-delay="150"
    :open-on-click="false"
    :eager="false"
    @update:model-value="onOpen"
  >
    <div class="reaction-preview">
      <StampImage v-if="stamp" :id="stamp.stampId" :size="48" />
      <div class="reaction-info">
        <span v-if="stamp" class="stamp-name">:{{ stampName(stamp.stampId) }}:</span>
        <div v-if="members.length" class="members">
          <v-avatar
            v-for="member in members"
            :key="member.traqId"
            size="24"
            color="primary-soft"
            class="member"
            role="img"
            :aria-label="'@' + member.traqId"
          >
            {{ member.traqId[0]?.toUpperCase() }}
            <v-tooltip activator="parent" location="top" :offset="6" :open-on-click="false">
              {{ member.displayName }} @{{ member.traqId }}
            </v-tooltip>
          </v-avatar>
          <span v-if="remaining > 0" class="remaining" :aria-label="`ほか${remaining}人`"
            >+{{ remaining }}</span
          >
        </div>
        <span v-else class="remaining">{{ count }}人</span>
      </div>
    </div>
  </v-tooltip>
</template>

<script setup lang="ts">
import { computed } from "vue";

import { useMe } from "../composables/useMe";
import { loadCatalog, stampName } from "../lib/stamps";
import type { QuestionSummary, StampReaction } from "../types/question";
import StampImage from "./StampImage.vue";

const props = defineProps<{
  reaction:
    | StampReaction
    | Pick<QuestionSummary, "interestCount" | "interested" | "interestPreview">;
}>();
const { me } = useMe();
const stamp = computed(() => ("stampId" in props.reaction ? props.reaction : undefined));
const count = computed(() =>
  "stampId" in props.reaction ? props.reaction.count : props.reaction.interestCount,
);
const members = computed(() => {
  const reaction = props.reaction;
  const mine = "stampId" in reaction ? reaction.stamped : reaction.interested;
  const preview = "stampId" in reaction ? reaction.memberPreview : reaction.interestPreview;
  const others = preview?.filter((member) => member.traqId !== me.value?.traqId) ?? [];
  return (mine && me.value ? [me.value, ...others] : others).slice(0, Math.min(count.value, 30));
});
const remaining = computed(() => count.value - members.value.length);

function onOpen(open: boolean) {
  if (open && stamp.value) void loadCatalog().catch(() => undefined);
}
</script>
<style scoped>
.reaction-preview {
  display: flex;
  align-items: center;
  gap: 8px;
  max-width: min(340px, calc(100vw - 32px));
  padding: 6px;
  background: var(--surface);
  border: 1px solid var(--border-card);
  border-radius: var(--radius-md);
  box-shadow: 0 3px 12px rgba(16, 24, 40, 0.12);
}
.reaction-info {
  min-width: 0;
  display: grid;
  gap: 4px;
}
.stamp-name {
  color: var(--text);
  font-size: 13px;
  font-weight: 600;
  overflow-wrap: anywhere;
}
.members {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}
.member {
  font-size: 12px;
  font-weight: 700;
}
.remaining {
  padding-inline: 3px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
}
</style>
