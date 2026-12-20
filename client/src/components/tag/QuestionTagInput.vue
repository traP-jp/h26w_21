<template>
  <v-autocomplete
    :id="inputId"
    :search="search"
    :aria-activedescendant="activeTag ? optionId(activeIndex) : undefined"
    :menu-props="menuProps"
    variant="outlined"
    density="compact"
    bg-color="surface"
    base-color="border"
    color="primary"
    menu-icon=""
    v-model:menu="menuOpen"
    :model-value="tags"
    :items="options"
    autocomplete="suppress"
    name="tag-entry"
    :disabled="disabled"
    :error-messages="combinedError"
    :messages="newTagNotice"
    :class="{ 'has-new-tags': !!newTagNotice }"
    hide-details="auto"
    hide-no-data
    multiple
    no-filter
    chips
    closable-chips
    :placeholder="placeholder"
    @keydown.capture="onKeydown"
    @compositionstart="composing = true"
    @compositionend="composing = false"
    @blur="composing = false"
    @update:search="onSearch"
    @update:focused="onFocus"
    @update:model-value="setTags"
  >
    <template #prepend-item>
      <p v-if="onlyNew" class="empty-tags">一致するタグがありません</p>
    </template>
    <template #item="{ props: itemProps, item, index }">
      <v-list-item
        v-bind="itemProps"
        :id="optionId(index)"
        class="tag-option"
        :class="{ 'is-current': item === activeTag, 'is-create': item === creation }"
        :title="
          item === creation
            ? '「' + item + '」を' + (showsNew(item) ? '新規追加' : '追加')
            : '#' + item
        "
        :aria-selected="item === activeTag"
        @mousemove="activeIndex = index"
      >
        <template v-if="item === creation" #prepend>
          <v-icon :icon="mdiPlusCircleOutline" size="18" />
        </template>
      </v-list-item>
    </template>
    <template #menu-footer v-if="activeTag">
      <div class="keys" aria-hidden="true">
        <span v-if="options.length > 1"><kbd>Tab</kbd> / <kbd>↑</kbd><kbd>↓</kbd> 選択</span>
        <span><kbd>Enter</kbd> 確定</span>
      </div>
    </template>

    <template #chip="{ props, item }">
      <v-chip
        v-bind="props"
        :class="{ 'is-new-tag-chip': showsNew(item) }"
        :color="showsNew(item) ? 'primary-soft' : 'background'"
        :title="showsNew(item) ? '新しいタグとして追加されます' : undefined"
        :close-label="showsNew(item) ? `新しいタグ「${item}」を削除` : `タグ「${item}」を削除`"
        variant="flat"
        border
      >
        <span class="tag">#{{ item }}</span>
        <span v-if="showsNew(item)" class="chip-new-badge">新規</span>
      </v-chip>
    </template>
  </v-autocomplete>
  <div v-if="inline" ref="menuHost" class="tag-menu-host" />
</template>

<script setup lang="ts">
import { mdiPlusCircleOutline } from "@mdi/js";
import { computed, nextTick, ref, watch } from "vue";

import { useTagInputSuggestions } from "@/composables/useTagSuggestions";
import {
  MAX_TAG_COUNT,
  moveTagSelection,
  normalizeTag,
  sameTags,
  tagChoices,
  tagValidationError,
  updateTags,
} from "@/lib/question";

const tags = defineModel<string[]>({ required: true });
const inputError = defineModel<string>("inputError", { default: "" });
const fieldProps = withDefaults(
  defineProps<{
    inputId: string;
    disabled: boolean;
    inline?: boolean;
    active?: boolean;
    errorMessage?: string;
    /** 検索の絞り込みに使う。まだない新しいタグとしての表示をしない。 */
    forSearch?: boolean;
    placeholder?: string;
  }>(),
  { active: true, placeholder: "タグを追加..." },
);

const menuHost = ref<HTMLElement>();
const menuProps = computed(() =>
  menuHost.value
    ? {
        attach: menuHost.value,
        locationStrategy: "static" as const,
        scrollStrategy: "none" as const,
        transition: false as const,
        maxHeight: 260,
      }
    : { offset: 5, maxHeight: 320 },
);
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
const choices = computed(() => {
  if (composing.value || searchError.value || tags.value.length >= MAX_TAG_COUNT)
    return { items: [] };
  return tagChoices(suggestions.value, tags.value, candidateTag.value);
});
const options = computed(() => choices.value.items);
const creation = computed(() => choices.value.creation);
const onlyNew = computed(
  () => creation.value && options.value.length === 1 && isNewTag(creation.value),
);
const showsNew = (tag: string) => !fieldProps.forSearch && isNewTag(tag);
const activeIndex = ref(0);
const activeTag = computed(() =>
  menuOpen.value && candidateTag.value ? options.value[activeIndex.value] : undefined,
);
const optionId = (index: number) => fieldProps.inputId + "-option-" + index;

const newSelectedTagCount = computed(() => tags.value.filter(showsNew).length);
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

watch(options, (items, previous) => {
  // 通信中の候補更新でも手動で移動した行を維持する。
  if (activeIndex.value)
    activeIndex.value = Math.max(0, items.indexOf(previous[activeIndex.value]));
});
watch([search, menuOpen], () => {
  activeIndex.value = 0;
});

function onFocus(value: boolean) {
  focused.value = value;
  if (value && candidateTag.value && options.value.length) menuOpen.value = true;
}

function onSearch(value: string) {
  // フォーカス移動時に Vuetify が送るリセットで下書きを消さない。
  if (focused.value) search.value = value;
}

function setTags(values: string[]) {
  if (values.length > tags.value.length) {
    search.value = "";
    void nextTick(() => {
      menuOpen.value = false;
    });
  }
  const next = updateTags(tags.value, values);
  if (!sameTags(tags.value, next)) tags.value = next;
}

function onKeydown(event: KeyboardEvent) {
  if (
    !(event.target instanceof HTMLInputElement) ||
    composing.value ||
    event.isComposing ||
    event.keyCode === 229 ||
    event.altKey ||
    event.ctrlKey ||
    event.metaKey
  )
    return;
  const { key } = event;
  if (!candidateTag.value) return;
  if (key === "Escape" && menuOpen.value) {
    event.preventDefault();
    event.stopPropagation();
    menuOpen.value = false;
    return;
  }
  if (!menuOpen.value) return;
  if (key === "Enter") {
    event.preventDefault();
    event.stopPropagation();
    if (!event.repeat && activeTag.value) setTags([...tags.value, activeTag.value]);
    return;
  }
  const next = moveTagSelection(key, event.shiftKey, activeIndex.value, options.value.length);
  if (next === undefined) return;
  event.preventDefault();
  event.stopPropagation();
  activeIndex.value = next;
  void nextTick(() =>
    document.getElementById(optionId(activeIndex.value))?.scrollIntoView({ block: "nearest" }),
  );
}
</script>

<style scoped>
.tag-menu-host:empty {
  display: none;
}
.tag-menu-host :deep(.v-overlay),
.tag-menu-host :deep(.v-overlay__content) {
  position: static;
  width: 100%;
}
.tag-menu-host :deep(.v-overlay__content) {
  border: 1px solid var(--border-card);
  border-radius: var(--radius-md);
  box-shadow: none;
}
.tag-option {
  margin-inline: 5px;
  padding-inline: 12px;
  min-height: 40px;
}
.tag-option.is-current {
  background: var(--primary-soft);
  color: var(--primary-text);
}
.is-current :deep(.v-list-item-title) {
  font-weight: 700;
}
.tag-option.is-create {
  color: var(--primary-text);
  border-top: 1px solid var(--border);
  margin-top: 4px;
}
.is-create :deep(.v-list-item-spacer) {
  width: 8px;
}
.empty-tags {
  padding: 8px 16px;
  font-size: 13px;
  color: var(--text-muted);
  margin: 0;
}
.keys {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 16px;
  justify-content: flex-end;
  border-top: 1px solid var(--border);
  padding: 9px 12px;
  font-size: 12px;
  color: var(--text-secondary);
}
kbd {
  display: inline-block;
  font: inherit;
  border: 1px solid var(--border-card);
  border-radius: 4px;
  padding: 1px 5px;
  margin-right: 2px;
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
  color: var(--primary-text);
}
</style>
