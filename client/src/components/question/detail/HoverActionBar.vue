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
          >
            <v-icon :icon="mdiTagMultipleOutline" size="16" />
          </button>
        </template>
      </TagEditPopover>
      <span class="bar-divider" aria-hidden="true" />
    </template>

    <StampPickerMenu
      v-if="canStamp"
      v-model:open="stampOpen"
      @select="emit('select-stamp', $event)"
    >
      <template #activator="{ props: stampProps }">
        <button
          v-bind="stampProps"
          type="button"
          class="action-btn"
          :disabled="disabled"
          aria-label="スタンプを追加"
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
      @click="emit('edit')"
    >
      <v-icon :icon="mdiPencilOutline" size="16" />
    </button>

    <button
      v-if="onCopyMarkdown"
      type="button"
      class="action-btn"
      aria-label="Markdown をコピー"
      :class="{ copied: copiedTarget === 'markdown' }"
      @click="copyMarkdown"
    >
      <v-icon
        :icon="copiedTarget === 'markdown' ? mdiCheck : mdiContentCopy"
        size="16"
        :color="copiedTarget === 'markdown' ? 'primary' : undefined"
      />
    </button>

    <button
      type="button"
      class="action-btn"
      aria-label="リンクをコピー"
      :class="{ copied: copiedTarget === 'link' }"
      @click="copyLink"
    >
      <v-icon
        :icon="copiedTarget === 'link' ? mdiCheck : mdiLinkVariant"
        size="16"
        :color="copiedTarget === 'link' ? 'primary' : undefined"
      />
    </button>
  </div>
</template>

<script setup lang="ts">
import {
  mdiCheck,
  mdiContentCopy,
  mdiEmoticonPlusOutline,
  mdiLinkVariant,
  mdiPencilOutline,
  mdiTagMultipleOutline,
} from "@mdi/js";
import { onBeforeUnmount, ref, watch } from "vue";

import StampPickerMenu from "@/components/reaction/StampPickerMenu.vue";
import TagEditPopover from "@/components/tag/TagEditPopover.vue";

const props = defineProps<{
  kind: "question" | "answer";
  canEdit: boolean;
  canStamp: boolean;
  disabled?: boolean;
  tags?: readonly string[];
  onSaveTags?: (tags: string[]) => Promise<void>;
  onCopyLink?: () => Promise<boolean>;
  onCopyMarkdown?: () => Promise<boolean>;
}>();

const emit = defineEmits<{
  edit: [];
  "select-stamp": [stampId: string];
  "menu-open": [value: boolean];
}>();

const tagOpen = ref(false);
const stampOpen = ref(false);
const copiedTarget = ref<"link" | "markdown" | null>(null);
let copiedTimer: ReturnType<typeof setTimeout> | undefined;

watch([tagOpen, stampOpen], ([t, s]) => {
  emit("menu-open", t || s);
});

onBeforeUnmount(() => {
  if (copiedTimer !== undefined) clearTimeout(copiedTimer);
});

async function runCopy(target: "link" | "markdown", action?: () => Promise<boolean>) {
  const ok = (await action?.()) ?? false;
  if (!ok) return;
  copiedTarget.value = target;
  if (copiedTimer !== undefined) clearTimeout(copiedTimer);
  copiedTimer = setTimeout(() => {
    copiedTarget.value = null;
    copiedTimer = undefined;
  }, 1500);
}

function copyLink() {
  return runCopy("link", props.onCopyLink);
}

function copyMarkdown() {
  return runCopy("markdown", props.onCopyMarkdown);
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
  position: relative;
}
.action-btn:is(:hover, :focus-visible):not(:disabled) {
  background: var(--primary-soft);
  color: var(--primary);
}
@media (hover: hover) {
  .hover-bar:not(:has([aria-expanded="true"]))
    .action-btn:is(:hover, :focus-visible):not(:disabled):not(.copied)::after {
    content: attr(aria-label);
    position: absolute;
    top: calc(100% + 6px);
    right: -8px;
    z-index: 3;
    pointer-events: none;
    white-space: nowrap;
    border-radius: 6px;
    font-size: 12px;
    line-height: 18px;
    background: #222b39;
    color: white;
    padding: 6px 10px;
  }
}

.action-btn:disabled {
  opacity: 0.45;
  cursor: default;
}
</style>
