<template>
  <span
    v-if="stampEmoji(id)"
    aria-hidden="true"
    :style="{ fontSize: size + 'px', lineHeight: 1 }"
    >{{ stampEmoji(id) }}</span
  >
  <img
    v-else-if="catalog.length && broken !== id"
    :src="apiBase + '/api/stamps/' + encodeURIComponent(id) + '/image'"
    :width="size"
    :height="size"
    alt=""
    loading="lazy"
    @error="broken = id"
  />
  <v-icon v-else :icon="mdiImageOffOutline" :size="size" />
</template>
<script setup lang="ts">
import { mdiImageOffOutline } from "@mdi/js";
import { ref } from "vue";

import { apiBase } from "../lib/api";
import { stampEmoji, catalog } from "../lib/stamps";
defineProps<{ id: string; size: number }>();
const broken = ref("");
</script>
<style scoped>
img {
  object-fit: contain;
  vertical-align: middle;
}
</style>
