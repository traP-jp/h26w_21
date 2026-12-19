<template>
  <v-avatar :size="size" :color="color" class="user-icon">
    <img
      v-if="!failed"
      :src="userIconUrl(traqId, size)"
      alt=""
      loading="lazy"
      decoding="async"
      class="icon-image"
      @error="onError"
    />
    <!-- 文字の大きさと色は、使う側のクラスで決める。 -->
    <span v-else class="icon-initial">{{ userInitial(traqId) }}</span>
    <slot />
  </v-avatar>
</template>

<script lang="ts">
// 取得に失敗した ID は覚えておき、同じ画面に何度出てきても取りにいかない（traQ にいない ID など）。
const failedIds = new Set<string>();
</script>

<script setup lang="ts">
import { ref, watch } from "vue";

import { userIconUrl, userInitial } from "@/lib/userIcon";

const props = withDefaults(defineProps<{ traqId: string; size: number; color?: string }>(), {
  color: "border",
});

const failed = ref(failedIds.has(props.traqId));
watch(
  () => props.traqId,
  (id) => {
    failed.value = failedIds.has(id);
  },
);

function onError() {
  failedIds.add(props.traqId);
  failed.value = true;
}
</script>

<style scoped>
.user-icon {
  flex-shrink: 0;
  user-select: none;
}

.icon-image {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.icon-initial {
  font-weight: 700;
  line-height: 1;
}
</style>
