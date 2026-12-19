<template>
  <PostDialog
    v-model="open"
    title="新しく質問する"
    :busy="navigating"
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
      <div v-if="created && navigationFailed" role="status">
        質問を投稿しました。詳細画面に移動できませんでした。
        <a :href="router.resolve(created).href" @click.prevent="showQuestion">投稿した質問を見る</a>
      </div>
      <QuestionCreateForm v-else :busy="navigating" @cancel="requestClose" @saved="onSaved" />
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

import PostDialog from "@/components/post/PostDialog.vue";
import type { SavedQuestion } from "@/types/question";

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
const navigating = ref(false);
const navigationFailed = ref(false);

watch(open, (value) => {
  if (value) {
    created.value = undefined;
    navigationFailed.value = false;
  }
});

function onSaved({ id }: SavedQuestion) {
  // 再試行するのは詳細への遷移だけにして、投稿済みの質問を再送信させない。
  created.value = {
    name: "question-detail",
    params: { id },
    replace: direct.value,
    state: { questionCreated: true },
  };
  void showQuestion();
}

async function showQuestion() {
  if (!created.value || navigating.value) return;
  navigating.value = true;
  try {
    const failure = await router.push(created.value);
    if (failure && !isNavigationFailure(failure, NavigationFailureType.duplicated)) {
      navigationFailed.value = true;
      return;
    }
  } catch {
    navigationFailed.value = true;
    return;
  } finally {
    navigating.value = false;
  }
  navigationFailed.value = false;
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
