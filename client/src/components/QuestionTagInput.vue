<template>
  <v-combobox
    :id="inputId"
    v-model:search="search"
    :model-value="tags"
    :items="suggestions"
    :disabled="disabled"
    :error-messages="combinedError"
    hide-details="auto"
    multiple
    no-filter
    trim-values
    closable-chips
    placeholder="タグを追加..."
    @compositionstart="composing = true"
    @compositionend="composing = false"
    @blur="composing = false"
    @update:model-value="setTags"
  >
    <template #chip="{ props, item }">
      <v-chip
        v-bind="props"
        :close-label="`タグ「${item}」を削除`"
        color="background"
        variant="flat"
        border
      >
        <span class="tag">#{{ item }}</span>
      </v-chip>
    </template>
  </v-combobox>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";

import { useTagSuggestions } from "../composables/useTagSuggestions";
import {
  MAX_TAG_COUNT,
  normalizeTag,
  sameTags,
  tagValidationError,
  updateTags,
} from "../lib/question";

const tags = defineModel<string[]>({ required: true });
const inputError = defineModel<string>("inputError", { default: "" });
const fieldProps = defineProps<{ inputId: string; disabled: boolean; errorMessage?: string }>();
const search = ref("");
const composing = ref(false);
const suggestions = useTagSuggestions(() => search.value, {
  paused: () => composing.value,
  enabled: () => !fieldProps.disabled,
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

function setTags(values: string[]) {
  const next = updateTags(tags.value, values);
  if (!sameTags(tags.value, next)) tags.value = next;
}
</script>

<style scoped>
.tag {
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
