<template>
  <div class="hover-bar" role="toolbar" aria-label="投稿操作">
    <template v-if="kind === 'question' && onSaveTags">
      <TagEditPopover
        v-model:open="tagOpen"
        :tags="tags ?? []"
        :disabled="disabled"
        :save="onSaveTags"
      >
        <template #activator="{ props: tagProps }">
          <button
            v-bind="tagProps"
            type="button"
            class="action-btn"
            :disabled="disabled"
            aria-label="タグを編集"
            title="タグを編集"
          >
            <v-icon :icon="mdiTagMultipleOutline" size="16" />
          </button>
        </template>
      </TagEditPopover>
      <span class="bar-divider" aria-hidden="true" />
    </template>

    <button
      v-if="kind === 'question'"
      type="button"
      class="action-btn is-disabled"
      aria-disabled="true"
      aria-label="質問へのスタンプは準備中です"
      title="質問へのスタンプは準備中です"
    >
      <v-icon :icon="mdiEmoticonPlusOutline" size="16" />
    </button>
    <StampPickerMenu v-else v-model:open="stampOpen" @select="emit('select-stamp', $event)">
      <template #activator="{ props: stampProps }">
        <button
          v-bind="stampProps"
          type="button"
          class="action-btn"
          :disabled="disabled"
          aria-label="スタンプを追加"
          title="スタンプを追加"
        >
          <v-icon :icon="mdiEmoticonPlusOutline" size="16" />
        </button>
      </template>
    </StampPickerMenu>

    <button
      v-if="canEdit"
      type="button"
      class="action-btn"
      :disabled="disabled"
      :aria-label="kind === 'question' ? '質問を編集' : '回答を編集'"
      title="編集"
      @click="emit('edit')"
    >
      <v-icon :icon="mdiPencilOutline" size="16" />
    </button>

    <button
      type="button"
      class="action-btn"
      aria-label="リンクをコピー"
      title="リンクをコピー"
      @click="copyLink"
    >
      <v-icon
        :icon="copied ? mdiCheck : mdiLinkVariant"
        size="16"
        :color="copied ? 'primary' : undefined"
      />
    </button>
  </div>
</template>

<script setup lang="ts">
import {
  mdiCheck,
  mdiEmoticonPlusOutline,
  mdiLinkVariant,
  mdiPencilOutline,
  mdiTagMultipleOutline,
} from "@mdi/js";
import { onBeforeUnmount, ref, watch } from "vue";

import StampPickerMenu from "./StampPickerMenu.vue";
import TagEditPopover from "./TagEditPopover.vue";

const props = defineProps<{
  kind: "question" | "answer";
  canEdit: boolean;
  disabled?: boolean;
  tags?: readonly string[];
  onSaveTags?: (tags: string[]) => Promise<void>;
  onCopyLink?: () => Promise<boolean>;
}>();

const emit = defineEmits<{
  edit: [];
  "select-stamp": [stampId: string];
  "menu-open": [value: boolean];
}>();

const tagOpen = ref(false);
const stampOpen = ref(false);
const copied = ref(false);
let copiedTimer: ReturnType<typeof setTimeout> | undefined;

watch([tagOpen, stampOpen], ([t, s]) => {
  emit("menu-open", t || s);
});

onBeforeUnmount(() => {
  if (copiedTimer !== undefined) clearTimeout(copiedTimer);
});

async function copyLink() {
  const ok = (await props.onCopyLink?.()) ?? false;
  if (!ok) return;
  copied.value = true;
  if (copiedTimer !== undefined) clearTimeout(copiedTimer);
  copiedTimer = setTimeout(() => {
    copied.value = false;
    copiedTimer = undefined;
  }, 1500);
}
</script>

<style scoped>
.hover-bar {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  height: 28px;
  padding-inline: 4px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background-color: var(--surface);
  box-shadow: 0 2px 6px rgba(16, 24, 40, 0.08);
}

.bar-divider {
  width: 1px;
  height: 14px;
  margin-inline: 2px;
  background-color: var(--border);
}

.action-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 24px;
  border: 0;
  border-radius: 3px;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
}

.action-btn:hover:not(:disabled):not(.is-disabled) {
  background-color: var(--subtle);
  color: var(--text);
}

.action-btn:disabled,
.action-btn.is-disabled {
  opacity: 0.45;
  cursor: default;
}
</style>
