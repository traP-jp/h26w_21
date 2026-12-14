<template>
  <v-combobox
    :id="inputId"
    :model-value="tags"
    :disabled="disabled"
    multiple
    trim-values
    chips
    closable-chips
    single-line
    hide-no-data
    placeholder="タグを追加..."
    @update:model-value="setTags"
  >
    <template #chip="{ props, item }">
      <v-chip
        v-bind="props"
        :close-label="`タグ「${item}」を削除`"
        size="small"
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
import { sameTags, updateTags } from "../lib/question";

const tags = defineModel<string[]>({ required: true });
defineProps<{ inputId: string; disabled: boolean }>();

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
