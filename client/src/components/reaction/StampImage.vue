<template>
  <img
    v-if="broken !== id"
    :key="id"
    :src="stampImageUrl(id)"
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

import { stampImageUrl } from "@/lib/stamps";

defineProps<{ id: string; size: number }>();
const broken = ref("");
</script>
<style scoped>
img {
  object-fit: contain;
  vertical-align: middle;
}
</style>
