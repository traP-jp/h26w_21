<template>
  <PostDialog
    v-model="open"
    title="新しく質問する"
    :saving="saving"
    max-width="760"
    scrim="#101828"
    :opacity="0.45"
    @after-leave="created = undefined"
  >
    <template #activator="{ props }">
      <v-btn
        v-bind="props"
        color="primary"
        variant="flat"
        height="40"
        :prepend-icon="mdiPlus"
        class="ask-button"
      >
        質問する
      </v-btn>
    </template>

    <p v-if="created" role="status">
      質問を投稿しました。<RouterLink :to="created" :replace="direct"
        >投稿した質問を見る</RouterLink
      >
    </p>
    <QuestionCreateForm v-else @cancel="open = false" @saving="saving = $event" @saved="onSaved" />
  </PostDialog>
</template>

<script setup lang="ts">
import { mdiPlus } from "@mdi/js";
import { computed, defineAsyncComponent, ref } from "vue";
import { RouterLink, useRoute, useRouter, type RouteLocationRaw } from "vue-router";

import type { SavedQuestion } from "../types/question";
import PostDialog from "./PostDialog.vue";

const QuestionCreateForm = defineAsyncComponent(() => import("./QuestionCreateForm.vue"));
const route = useRoute();
const router = useRouter();
const direct = computed(() => route.name === "question-new");
const activated = ref(false);
const open = computed({
  get: () => direct.value || activated.value,
  set(value: boolean) {
    activated.value = value;
    if (!value && direct.value) void router.replace({ name: "home", query: route.query });
  },
});
const saving = ref(false);
const created = ref<RouteLocationRaw>();

async function onSaved({ id }: SavedQuestion) {
  // 詳細の読み込み中や遷移に失敗した場合も、同じ質問を再送信させない。
  created.value = { name: "question-detail", params: { id } };
  const failure = await router.push({ ...created.value, replace: direct.value });
  if (!failure) activated.value = false;
}
</script>

<style scoped>
@media (max-width: 599.98px) {
  .ask-button {
    padding-inline: 10px;
  }
}
</style>
