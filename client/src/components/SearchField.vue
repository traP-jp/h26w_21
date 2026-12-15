<template>
  <form role="search" @submit.prevent="search">
    <v-text-field
      v-model="input"
      :list="tagSearch ? listId : undefined"
      type="search"
      :label="tagSearch ? 'タグで検索（完全一致）' : '質問・回答を全文検索'"
      single-line
      :prepend-inner-icon="mdiMagnify"
      @compositionstart="composing = true"
      @compositionend="composing = false"
    />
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
import { normalizeTag } from "../lib/question";
import { questionTagLocation } from "../lib/questionRoutes";

const props = defineProps<{ tagSearch?: boolean }>();
const route = useRoute();
const router = useRouter();
const listId = useId();
const applied = computed(() => {
  const value = props.tagSearch ? route.query.tag : route.query.fullText;
  return route.name === "home" && typeof value === "string" ? value : "";
});
const input = ref(applied.value);
const composing = ref(false);
const tags = useTagSuggestions(() => input.value, {
  paused: () => composing.value,
  enabled: () => !!props.tagSearch,
});

function search() {
  if (composing.value) return;
  const value = props.tagSearch ? normalizeTag(input.value) : input.value.trim();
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
watch([input, composing], (_, __, onCleanup) => {
  if (route.name !== "home" || composing.value) return;
  const timer = setTimeout(search, 300);
  onCleanup(() => clearTimeout(timer));
});
</script>
