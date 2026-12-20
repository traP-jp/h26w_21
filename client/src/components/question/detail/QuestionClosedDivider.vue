<template>
  <div class="closed-divider" role="separator" :aria-label="label">
    <span class="closed-divider-label" aria-hidden="true">
      <v-icon :icon="mdiCheckCircleOutline" size="16" />
      <strong>質問が閉じられました</strong>
      <time :datetime="closedAt">{{ formatted }}</time>
    </span>
  </div>
</template>

<script setup lang="ts">
import { mdiCheckCircleOutline } from "@mdi/js";
import { computed } from "vue";

import { formatPostDate } from "@/lib/post";

const props = defineProps<{ closedAt: string }>();

const formatted = computed(() => formatPostDate(props.closedAt));
const label = computed(() => `${formatted.value} に質問が閉じられました`);
</script>

<style scoped>
.closed-divider {
  display: flex;
  align-items: center;
  gap: 12px;
  /* 回答どうしの区切り線と同じく、線はカードの左右の端まで伸ばす。 */
  padding: 12px 0;
  /* 見出しの上の「この質問は閉じられています」と同じく、success の緑から作る。 */
  color: color-mix(in srgb, var(--success) 80%, black);
}

/* 一覧の端に来たときは、カードの縁との間を少し広げる。 */
.closed-divider:first-child {
  padding-top: 16px;
}

.closed-divider:last-child {
  padding-bottom: 16px;
}

.closed-divider::before,
.closed-divider::after {
  content: "";
  flex: 1 1 0;
  height: 1px;
  background-color: color-mix(in srgb, var(--success) 40%, var(--surface));
}

.closed-divider-label {
  display: inline-flex;
  flex-wrap: wrap;
  /* 書体の違う文言と日時は、箱の中央ではなくベースラインでそろえる。 */
  align-items: baseline;
  justify-content: center;
  gap: 4px 8px;
  font-size: 12px;
  line-height: 16px;
}

.closed-divider-label .v-icon {
  align-self: center;
}

.closed-divider-label strong {
  font-size: 13px;
}

/* 投稿者の行の日時と同じ書体にそろえる。 */
.closed-divider-label time {
  font-family: var(--font-byline);
  font-weight: 500;
  opacity: 0.8;
}
</style>
