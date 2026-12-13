<template>
  <AppHeader />

  <v-main tag="div">
    <main class="placeholder">
      <v-sheet border class="placeholder-box">
        <h1 class="placeholder-title">{{ title }}</h1>
        <p class="placeholder-text">{{ description }}</p>
        <v-btn :to="{ name: 'home' }" color="primary" variant="flat"> ホームに戻る </v-btn>
      </v-sheet>
    </main>
  </v-main>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";

import AppHeader from "../components/AppHeader.vue";

const route = useRoute();

const title = computed(() => {
  const value = route.meta.title;
  return typeof value === "string" ? value : "ページが見つかりません";
});

const description = computed(() =>
  route.name === "not-found"
    ? "指定されたページは見つかりませんでした。"
    : "このページは準備中です。",
);
</script>

<style scoped>
.placeholder {
  display: flex;
  justify-content: center;
  padding: 64px 24px;
}

.placeholder-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  width: 100%;
  max-width: 480px;
  padding: 32px 24px;
  border-radius: var(--radius-md);
  text-align: center;
}

.placeholder-title {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
}

.placeholder-text {
  margin: 0;
  font-size: 14px;
  color: var(--text-secondary);
}
</style>
