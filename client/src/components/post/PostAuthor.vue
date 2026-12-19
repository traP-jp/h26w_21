<template>
  <div class="author">
    <!-- アイコンは仮置き -->
    <v-avatar size="24" color="border" class="avatar" aria-hidden="true">
      {{ post.author.traqId.slice(0, 1).toUpperCase() }}
    </v-avatar>
    <strong>{{ post.author.displayName }}</strong>
    <span class="byline">
      <span>@{{ post.author.traqId }}</span>
      <span aria-hidden="true">・</span>
      <time :datetime="post.createdAt">{{ postedAt }}</time>
    </span>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";

import { formatPostDate } from "@/lib/post";
import type { AnswerDetail, QuestionDetail } from "@/types/question";

const props = defineProps<{ post: QuestionDetail | AnswerDetail }>();
const postedAt = computed(() => {
  const { post } = props;
  const timestamp = formatPostDate(post.createdAt);
  if (post.updatedAt === post.createdAt) return timestamp;
  return timestamp + ("title" in post ? "（更新済み）" : "（編集済み）");
});
</script>

<style scoped>
.author {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  min-width: 0;
  overflow-wrap: anywhere;
  font-size: 12px;
  line-height: 18px;
  color: var(--text-muted);
}

.avatar {
  font-weight: 700;
  font-size: 11px;
}

strong {
  font-size: 13px;
  color: var(--text);
}

/* 一覧のカードの投稿者表示と同じ書体・詰め方にそろえる。 */
.byline {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  font-family: var(--font-byline);
  font-size: 13px;
  font-weight: 500;
}
</style>
