<template>
  <form role="search" @submit.prevent="search">
    <v-text-field
      v-model="input"
      :list="listId"
      type="search"
      label="タグで検索（完全一致）"
      single-line
      :prepend-inner-icon="mdiMagnify"
      @compositionstart="composing = true"
      @compositionend="composing = false"
    />
    <datalist :id="listId">
      <option v-for="tag in tags" :key="tag" :value="tag" />
    </datalist>
  </form>
</template>

<script setup lang="ts">
import { mdiMagnify } from "@mdi/js";
import { ref, useId, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import { useTagSuggestions } from "../composables/useTagSuggestions";
import { normalizeTag } from "../lib/question";
import { questionTagLocation } from "../lib/questionRoutes";

const props = defineProps<{ tag?: string }>();
const route = useRoute();
const router = useRouter();
const listId = useId();
const input = ref(props.tag ?? "");
const composing = ref(false);
const tags = useTagSuggestions(() => input.value, { paused: () => composing.value });

function search() {
  if (composing.value) return;
  const tag = normalizeTag(input.value);
  if (route.name !== "home") {
    void router.push(questionTagLocation(tag));
  } else if (tag !== (props.tag ?? "")) {
    void router.replace(questionTagLocation(tag, route.query));
  }
}

watch(
  () => props.tag,
  (tag) => {
    input.value = tag ?? "";
  },
);
watch([input, composing], (_, __, onCleanup) => {
  if (route.name !== "home" || composing.value) return;
  const timer = setTimeout(search, 300);
  onCleanup(() => clearTimeout(timer));
});
</script>
