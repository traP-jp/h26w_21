<template>
  <form role="search" @submit.prevent="search">
    <v-text-field
      v-model="input"
      :list="tagSearch ? listId : undefined"
      type="search"
      :label="tagSearch ? 'タグで検索（完全一致）' : '質問・回答を全文検索'"
      :error="!!errorMessage"
      :aria-describedby="errorMessage ? errorId : undefined"
      hide-details
      single-line
      :prepend-inner-icon="mdiMagnify"
      @compositionstart="composing = true"
      @compositionend="composing = false"
      @blur="composing = false"
    />
    <v-tooltip
      :model-value="!!errorMessage"
      activator="parent"
      location="bottom start"
      :open-on-hover="false"
      :open-on-focus="false"
      :open-on-click="false"
      content-class="bg-error text-white"
    >
      <span aria-hidden="true">{{ errorMessage }}</span>
    </v-tooltip>
    <p v-if="errorMessage" :id="errorId" role="alert" class="d-sr-only">
      {{ errorMessage }}
    </p>
    <datalist v-if="tagSearch" :id="listId">
      <option v-for="tag in tags" :key="tag" :value="tag" />
    </datalist>
  </form>
</template>

<script setup lang="ts">
import { mdiMagnify } from "@mdi/js";
import { computed, ref, useId, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import { useTagSuggestions } from "../composables/useTagSuggestions";
import { hasPostText, postTextLength } from "../lib/post";
import { MAX_SEARCH_LENGTH, normalizeTag, tagValidationError } from "../lib/question";
import { questionTagLocation } from "../lib/questionRoutes";

const props = defineProps<{ tagSearch?: boolean }>();
const route = useRoute();
const router = useRouter();
const listId = useId();
const errorId = useId();
const applied = computed(() => {
  const value = props.tagSearch ? route.query.tag : route.query.fullText;
  return route.name === "home" && typeof value === "string" ? value : "";
});
const input = ref(applied.value);
const composing = ref(false);
const normalized = computed(() => {
  if (props.tagSearch) return normalizeTag(input.value);
  const trimmed = input.value.trim();
  return hasPostText(trimmed) ? trimmed : "";
});
const errorMessage = computed(() => {
  const value = normalized.value;
  if (!value) return "";
  if (props.tagSearch) return tagValidationError(value);
  return postTextLength(value) > MAX_SEARCH_LENGTH
    ? `検索キーワードは${MAX_SEARCH_LENGTH}文字以内で入力してください。`
    : "";
});
const tags = useTagSuggestions(() => input.value, {
  paused: () => composing.value,
  enabled: () => !!props.tagSearch,
});

function search() {
  if (composing.value || errorMessage.value) return;
  const value = normalized.value;
  const query = route.name === "home" ? route.query : {};
  const location = props.tagSearch
    ? questionTagLocation(value, query)
    : { name: "home", query: { ...query, fullText: value || undefined } };
  if (route.name !== "home") {
    void router.push(location);
  } else if (value !== applied.value) {
    void router.replace(location);
  }
}

watch(applied, (value) => {
  input.value = value;
});
watch(
  () => route.fullPath,
  () => {
    if (errorMessage.value && input.value !== applied.value) {
      input.value = applied.value;
    }
  },
);
watch([input, composing], (_, __, onCleanup) => {
  if (route.name !== "home" || composing.value || errorMessage.value) return;
  const timer = setTimeout(search, 300);
  onCleanup(() => clearTimeout(timer));
});
</script>
