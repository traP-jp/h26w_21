<template>
  <PostDialog
    v-model="open"
    title="新しく質問する"
    :busy="navigation === 'pending'"
    :close-on-back="!direct"
    max-width="720"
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

    <template #default="{ requestClose }">
      <div v-if="created" role="status">
        質問を投稿しました。
        <span v-if="navigation === 'pending'">詳細画面に移動しています。</span>
        <template v-if="navigation === 'failed'">
          詳細画面に移動できませんでした。
          <a :href="router.resolve(created).href" @click.prevent="showQuestion"
            >投稿した質問を見る</a
          >
        </template>
      </div>
      <QuestionCreateForm v-else @cancel="requestClose" @saved="onSaved" />
    </template>
  </PostDialog>
</template>

<script setup lang="ts">
import { mdiPlus } from "@mdi/js";
import { computed, defineAsyncComponent, ref, watch } from "vue";
import {
  isNavigationFailure,
  NavigationFailureType,
  useRoute,
  useRouter,
  type RouteLocationRaw,
} from "vue-router";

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
const created = ref<RouteLocationRaw>();
const navigation = ref<"pending" | "failed">();

watch(open, (value) => {
  if (value) created.value = undefined;
});

function onSaved({ id }: SavedQuestion) {
  // 再試行するのは詳細への遷移だけにして、投稿済みの質問を再送信させない。
  created.value = { name: "question-detail", params: { id }, replace: direct.value };
  void showQuestion();
}

async function showQuestion() {
  if (!created.value || navigation.value === "pending") return;
  navigation.value = "pending";
  try {
    const failure = await router.push(created.value);
    if (failure && !isNavigationFailure(failure, NavigationFailureType.duplicated)) {
      navigation.value = "failed";
      return;
    }
  } catch {
    navigation.value = "failed";
    return;
  }
  navigation.value = undefined;
  activated.value = false;
}
</script>

<style scoped>
@media (max-width: 599.98px) {
  .ask-button {
    padding-inline: 10px;
  }
}
</style>
