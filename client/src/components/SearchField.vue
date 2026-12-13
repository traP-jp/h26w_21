<template>
  <v-text-field
    :model-value="composingValue ?? keyword"
    type="search"
    label="質問をキーワード検索"
    single-line
    :prepend-inner-icon="mdiMagnify"
    @update:model-value="onInput"
    @compositionstart="composingValue = keyword"
    @compositionend="onCompositionEnd"
  />
</template>

<script setup lang="ts">
import { mdiMagnify } from "@mdi/js";
import { ref } from "vue";

const keyword = defineModel<string>({ required: true });
// IME 変換中の文字列は、確定するまで検索条件に反映しない。
const composingValue = ref<string>();

function onInput(value: string) {
  if (composingValue.value !== undefined) {
    composingValue.value = value;
  } else {
    keyword.value = value;
  }
}

function onCompositionEnd() {
  if (composingValue.value !== undefined) {
    keyword.value = composingValue.value;
    composingValue.value = undefined;
  }
}
</script>
