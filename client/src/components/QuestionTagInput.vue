<template>
  <v-combobox
    :id="inputId"
    ref="comboboxRef"
    v-model:menu="menuOpen"
    :model-value="tags"
    :items="suggestions"
    autocomplete="suppress"
    name="tag-entry"
    :disabled="disabled"
    :error-messages="combinedError"
    :messages="newTagNotice"
    :class="{ 'has-new-tags': !!newTagNotice }"
    hide-details="auto"
    :hide-no-data="!canCreateCandidate"
    multiple
    no-filter
    trim-values
    closable-chips
    placeholder="タグを追加..."
    @keydown.tab.capture="completeTag"
    @compositionstart="composing = true"
    @compositionend="composing = false"
    @blur="composing = false"
    @update:search="search = $event"
    @update:focused="focused = $event"
    @update:model-value="setTags"
  >
    <template #prepend-item>
      <template v-if="canCreateCandidate">
        <v-list-item
          link
          slim
          class="create-tag-item"
          :aria-label="`新しいタグ「#${candidateTag}」を追加`"
          @click.stop="addCandidateTag"
        >
          <template #prepend>
            <v-icon :icon="mdiPlusCircleOutline" size="18" color="primary" />
          </template>
          <v-list-item-title class="create-tag-title">#{{ candidateTag }}</v-list-item-title>
          <v-list-item-subtitle class="create-tag-subtitle">
            新しいタグとして追加（Enter）
          </v-list-item-subtitle>
          <template #append>
            <span class="new-tag-badge">新規</span>
          </template>
        </v-list-item>
        <v-divider v-if="suggestions.length > 0" class="create-tag-divider" />
      </template>
    </template>

    <template #no-data />

    <template #item="{ props: itemProps, item }">
      <v-list-item
        v-bind="itemProps"
        :title="`#${item}`"
        :class="{ 'tab-target': item === tabTarget }"
      >
        <template #append v-if="item === tabTarget"
          ><span class="tab-hint">Tab で選択</span></template
        >
        <template #prepend="{ isSelected }">
          <v-checkbox-btn
            :model-value="isSelected"
            :ripple="false"
            tabindex="-1"
            aria-hidden="true"
            @click.prevent
          />
        </template>
      </v-list-item>
    </template>

    <template #chip="{ props, item }">
      <v-chip
        v-bind="props"
        :class="{ 'is-new-tag-chip': isNewTag(item) }"
        :color="isNewTag(item) ? 'primary-soft' : 'background'"
        :title="isNewTag(item) ? '新しいタグとして追加されます' : undefined"
        :close-label="isNewTag(item) ? `新しいタグ「${item}」を削除` : `タグ「${item}」を削除`"
        variant="flat"
        border
      >
        <span class="tag">#{{ item }}</span>
        <span v-if="isNewTag(item)" class="chip-new-badge">新規</span>
      </v-chip>
    </template>
  </v-combobox>
</template>

<script setup lang="ts">
import { mdiPlusCircleOutline } from "@mdi/js";
import { computed, nextTick, ref, watch } from "vue";
import type { VCombobox } from "vuetify/components";

import { useTagInputSuggestions } from "../composables/useTagSuggestions";
import {
  MAX_TAG_COUNT,
  normalizeTag,
  sameTags,
  tagValidationError,
  updateTags,
} from "../lib/question";

const tags = defineModel<string[]>({ required: true });
const inputError = defineModel<string>("inputError", { default: "" });
const fieldProps = withDefaults(
  defineProps<{ inputId: string; disabled: boolean; active?: boolean; errorMessage?: string }>(),
  { active: true },
);

const comboboxRef = ref<VCombobox | null>(null);
const menuOpen = ref(false);
const focused = ref(false);
const search = ref("");
const composing = ref(false);
const { suggestions, isNewTag } = useTagInputSuggestions(() => search.value, {
  paused: () => composing.value,
  enabled: () => !fieldProps.disabled && fieldProps.active,
});

const searchError = computed(() => {
  const candidate = normalizeTag(search.value);
  if (!candidate) return "";
  const formatError = tagValidationError(candidate);
  if (formatError) return formatError;
  if (!tags.value.includes(candidate) && tags.value.length >= MAX_TAG_COUNT) {
    return `タグは${MAX_TAG_COUNT}個以内で指定してください。`;
  }
  return "";
});
const combinedError = computed(() => searchError.value || fieldProps.errorMessage || "");

const candidateTag = computed(() => normalizeTag(search.value));
const canCreateCandidate = computed(
  () =>
    !composing.value &&
    !!candidateTag.value &&
    !searchError.value &&
    !tags.value.includes(candidateTag.value) &&
    isNewTag(candidateTag.value),
);
const newSelectedTagCount = computed(() => tags.value.filter((tag) => isNewTag(tag)).length);
const newTagNotice = computed(() =>
  !combinedError.value && newSelectedTagCount.value > 0
    ? `新しいタグが${newSelectedTagCount.value}件含まれています`
    : "",
);

watch(
  searchError,
  (value) => {
    inputError.value = value;
  },
  { immediate: true },
);

watch(
  () => fieldProps.disabled,
  (disabled) => {
    if (disabled) composing.value = false;
  },
);

watch(canCreateCandidate, async (canCreate) => {
  if (!canCreate || !focused.value || menuOpen.value) return;
  await nextTick();
  if (canCreateCandidate.value && focused.value) {
    menuOpen.value = true;
  }
});

function setTags(values: string[]) {
  const next = updateTags(tags.value, values);
  if (!sameTags(tags.value, next)) tags.value = next;
}

const tabTarget = computed(() =>
  candidateTag.value && !searchError.value && !composing.value
    ? suggestions.value.find((t) => !tags.value.includes(t))
    : undefined,
);
function completeTag(e: KeyboardEvent) {
  const tag = tabTarget.value;
  if (composing.value || e.altKey || e.metaKey || e.ctrlKey || e.isComposing || e.keyCode === 229)
    return;
  // VCombobox はフォーカスを失うと自由入力を確定する。Tab では新規タグを作らない。
  if (!menuOpen.value || !tag || e.shiftKey) {
    if (search.value) clearSearch();
    return;
  }
  e.preventDefault();
  e.stopPropagation();
  addTag(tag);
  menuOpen.value = false;
}
function addCandidateTag() {
  const candidate = candidateTag.value;
  if (!canCreateCandidate.value || !candidate) return;
  addTag(candidate);
}
function addTag(candidate: string) {
  setTags([...tags.value, candidate]);
  clearSearch();
}

function clearSearch() {
  if (comboboxRef.value) {
    comboboxRef.value.search = "";
  }
  search.value = "";
}
</script>

<style scoped>
.tab-hint {
  font-size: 12px;
  color: var(--primary);
}
.tab-target {
  background-color: var(--primary-soft);
  border-radius: var(--radius-sm);
  margin-inline: 4px;
}

.create-tag-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--primary);
}

.create-tag-subtitle {
  font-size: 11px;
  color: var(--text-muted);
  opacity: 1;
}

.new-tag-badge {
  flex-shrink: 0;
  margin-left: 8px;
  padding: 1px 6px;
  border-radius: var(--radius-sm);
  background-color: var(--primary);
  color: rgb(var(--v-theme-on-primary));
  font-size: 10px;
  font-weight: 700;
  line-height: 16px;
}

.create-tag-divider {
  margin-block: 4px;
}

.v-chip.is-new-tag-chip {
  border-color: var(--primary-border);
  border-style: dashed;
}

.tag {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.chip-new-badge {
  flex-shrink: 0;
  margin-left: 5px;
  padding: 0 4px;
  border-radius: 3px;
  background-color: var(--primary);
  color: rgb(var(--v-theme-on-primary));
  font-size: 10px;
  font-weight: 700;
  line-height: 15px;
}

.has-new-tags :deep(.v-messages__message) {
  color: var(--primary);
}
</style>
