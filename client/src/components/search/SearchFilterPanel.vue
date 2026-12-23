<template>
  <v-card class="filter-panel" elevation="8" border>
    <div class="panel-header">
      <h2 class="panel-title">絞り込み</h2>
      <v-btn
        icon
        variant="text"
        size="28"
        rounded="sm"
        aria-label="閉じる"
        class="panel-close"
        @click="emit('close')"
      >
        <v-icon :icon="mdiClose" size="18" />
      </v-btn>
    </div>

    <form class="panel-form" @submit.prevent="applyFilters">
      <div class="panel-field">
        <label :for="categoryFieldId" class="field-label">カテゴリ</label>
        <v-select
          :id="categoryFieldId"
          v-model="draftCategory"
          :items="QUESTION_CATEGORY_OPTIONS"
          item-title="label"
          item-value="value"
          :menu-icon="mdiChevronDown"
          single-line
          hide-details
        />
      </div>

      <div class="panel-field">
        <label :for="tabId" class="field-label">ステータス</label>
        <v-select
          :id="tabId"
          v-model="draftTab"
          :items="QUESTION_TABS"
          item-title="label"
          item-value="value"
          :menu-icon="mdiChevronDown"
          single-line
          hide-details
        />
      </div>
      <div class="panel-field">
        <div class="label-row">
          <label :for="tagFieldId" class="field-label">タグ</label>
          <span class="field-hint">すべてを含む質問・完全一致</span>
        </div>
        <QuestionTagInput
          v-model="draftTags"
          v-model:input-error="tagError"
          :input-id="tagFieldId"
          :disabled="false"
          :active="open"
          for-search
          placeholder="タグ名で絞り込む…"
        />
      </div>

      <div class="panel-field">
        <div class="label-row">
          <label :for="authorFieldId" class="field-label">質問者</label>
          <span class="field-hint">traQ ID（完全一致・補完あり）</span>
        </div>
        <v-autocomplete
          :id="authorFieldId"
          :model-value="selectedAuthor"
          :search="draftAuthor"
          name="author-filter"
          autocomplete="suppress"
          :items="authorSuggestions"
          item-title="traqId"
          item-value="traqId"
          prefix="@"
          placeholder="traQ ID または表示名で検索…"
          :error-messages="authorError"
          hide-details="auto"
          clearable
          hide-no-data
          no-filter
          @blur="authorComposing = false"
          @compositionstart="authorComposing = true"
          @compositionend="authorComposing = false"
          @update:model-value="onAuthorSelection"
          @update:search="onAuthorSearch"
        >
          <template #item="{ props: itemProps, item }">
            <v-list-item v-bind="itemProps" :title="item.displayName">
              <template #append>
                <span class="author-id">@{{ item.traqId }}</span>
              </template>
            </v-list-item>
          </template>
        </v-autocomplete>
      </div>

      <v-divider />

      <div class="panel-footer">
        <v-btn variant="flat" height="36" class="soft-primary-btn" @click="resetDraftFilters">
          条件をクリア
        </v-btn>
        <div class="footer-actions">
          <v-btn variant="text" height="36" @click="emit('close')">キャンセル</v-btn>
          <v-btn
            type="submit"
            color="primary"
            variant="flat"
            height="36"
            :disabled="!!tagError || !!authorError"
          >
            絞り込む
          </v-btn>
        </div>
      </div>
    </form>
  </v-card>
</template>

<script setup lang="ts">
import { mdiChevronDown, mdiClose } from "@mdi/js";
import { computed, ref, useId, watch } from "vue";

import QuestionTagInput from "@/components/tag/QuestionTagInput.vue";
import { useAuthorSuggestions } from "@/composables/useAuthorSuggestions";
import {
  authorValidationError,
  normalizeAuthor,
  QUESTION_CATEGORY_OPTIONS,
  DEFAULT_QUESTION_TAB,
  QUESTION_TABS,
  type QuestionTab,
} from "@/lib/question";
import type { Category } from "@/types/question";

const props = defineProps<{
  open: boolean;
  tab: QuestionTab;
  category?: Category;
  tags: string[];
  author: string;
}>();

const emit = defineEmits<{
  close: [];
  apply: [filters: { tab?: QuestionTab; category?: Category; tags: string[]; author?: string }];
}>();

const tabId = useId();
const draftTab = ref(props.tab);
const categoryFieldId = useId();
const tagFieldId = useId();
const authorFieldId = useId();

const draftCategory = ref<Category | undefined>(props.category);
const draftTags = ref([...props.tags]);
const tagError = ref("");
const draftAuthor = ref(props.author);
const selectedAuthor = ref<string | null>(props.author || null);

const authorComposing = ref(false);

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      draftTab.value = props.tab;
      draftCategory.value = props.category;
      draftTags.value = [...props.tags];
      draftAuthor.value = props.author;
      selectedAuthor.value = props.author || null;
    }
  },
);

const authorSuggestions = useAuthorSuggestions(() => draftAuthor.value, {
  paused: () => authorComposing.value,
  enabled: () => props.open,
});

const authorError = computed(() => {
  const value = normalizeAuthor(draftAuthor.value);
  return value ? authorValidationError(value) : "";
});

function onAuthorSelection(traqId: string | null) {
  selectedAuthor.value = traqId;
  if (traqId) draftAuthor.value = traqId;
}

function onAuthorSearch(value: string | null) {
  draftAuthor.value = value ?? "";
  selectedAuthor.value = draftAuthor.value || null;
}

function resetDraftFilters() {
  draftTab.value = DEFAULT_QUESTION_TAB;
  draftCategory.value = undefined;
  draftTags.value = [];
  draftAuthor.value = "";
  selectedAuthor.value = null;
}

function applyFilters() {
  if (tagError.value || authorError.value) return;
  const author = normalizeAuthor(draftAuthor.value);
  emit("apply", {
    tab: draftTab.value === DEFAULT_QUESTION_TAB ? undefined : draftTab.value,
    category: draftCategory.value || undefined,
    tags: draftTags.value,
    author: author || undefined,
  });
}
</script>

<style scoped>
.filter-panel {
  max-height: calc(100dvh - 96px);
  overflow-y: auto;
  width: min(480px, calc(100vw - 24px));
  padding: 20px;
  border-color: var(--border);
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.panel-title {
  margin: 0;
  font-size: 14px;
  font-weight: 700;
  line-height: 20px;
}

.panel-close {
  color: var(--text-muted);
}

.panel-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.panel-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.label-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.field-label {
  font-size: 12px;
  font-weight: 700;
  line-height: 16px;
  color: var(--text);
}

.field-hint {
  font-size: 11px;
  line-height: 16px;
  color: var(--text-muted);
}

.author-id {
  margin-left: 12px;
  font-size: 12px;
  color: var(--text-muted);
}

.panel-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.footer-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
