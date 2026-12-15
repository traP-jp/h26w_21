<template>
  <v-combobox
    :id="inputId"
    v-model:search="search"
    :model-value="tags"
    :items="suggestions"
    :disabled="disabled"
    multiple
    no-filter
    trim-values
    closable-chips
    placeholder="タグを追加..."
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
import { ref } from "vue";

import { useTagSuggestions } from "../composables/useTagSuggestions";
import { sameTags, updateTags } from "../lib/question";

const tags = defineModel<string[]>({ required: true });
const fieldProps = defineProps<{ inputId: string; disabled: boolean }>();
const search = ref("");
const suggestions = useTagSuggestions(() => search.value, { enabled: () => !fieldProps.disabled });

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
