<template>
  <v-menu v-model="open" :close-on-content-click="false" location="top end" :offset="8">
    <template #activator="{ props: menuProps }"
      ><slot name="activator" :props="menuProps"
    /></template>
    <v-card class="picker-card" border elevation="6">
      <v-text-field
        v-model="query"
        placeholder="スタンプを検索"
        aria-label="スタンプを検索"
        :prepend-inner-icon="mdiMagnify"
        clearable
        hide-details
        single-line
        autofocus
        @keydown.enter="onEnter"
      />
      <div v-if="error" class="message" role="alert">
        スタンプを読み込めませんでした。<v-btn variant="text" @click="load">再試行</v-btn>
      </div>
      <div v-else-if="loading" class="message">読み込み中…</div>
      <div v-else-if="!items.length" class="message">一致するスタンプがありません</div>
      <div
        v-else
        ref="grid"
        class="grid"
        aria-label="スタンプ候補"
        @scroll="scrollTop = grid?.scrollTop ?? 0"
      >
        <div :style="{ height: Math.ceil(items.length / columns) * 32 + 'px' }">
          <div
            class="rows"
            :style="{
              gridTemplateColumns: 'repeat(' + columns + ', 32px)',
              transform: 'translateY(' + startRow * 32 + 'px)',
            }"
          >
            <button
              v-for="stamp in visible"
              :key="stamp.id"
              class="stamp-option"
              :class="{ first: !!search && stamp === items[0] }"
              type="button"
              :aria-label="':' + stamp.name + ':'"
              @mouseenter="hovered = stamp"
              @mouseleave="hovered = undefined"
              @focus="hovered = stamp"
              @blur="hovered = undefined"
              @click="emit('select', stamp.id)"
            >
              <StampImage :id="stamp.id" :size="24" />
            </button>
          </div>
        </div>
      </div>
      <div class="preview">
        <template v-if="preview"
          ><StampImage :id="preview.id" :size="32" /><span>:{{ preview.name }}:</span></template
        >
      </div>
      <div class="categories">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          :aria-label="tab.title"
          :title="tab.title"
          :aria-pressed="!search && category === tab.key"
          @click="
            category = tab.key;
            query = '';
          "
        >
          <v-icon :icon="tab.icon" size="20" />
        </button>
      </div>
    </v-card>
  </v-menu>
</template>
<script setup lang="ts">
import {
  mdiMagnify,
  mdiHistory,
  mdiApps,
  mdiEmoticonOutline,
  mdiPineTree,
  mdiFoodAppleOutline,
  mdiBasketball,
  mdiTrain,
  mdiLightbulbOutline,
  mdiHeartOutline,
  mdiFlagOutline,
  mdiAlphabetical,
} from "@mdi/js";
import { ref, computed, watch, shallowRef } from "vue";

import { traqIcon } from "@/assets/traq/traqIcon";
import emojiGroups from "@/assets/traq/unicode_emojis.json";
import { catalog, historyStamps, loadCatalog, matchStamps, type Stamp } from "@/lib/stamps";

import StampImage from "./StampImage.vue";

const open = defineModel<boolean>("open", { default: false });
const emit = defineEmits<{ select: [stampId: string] }>();
const groups = [
  ["顔・人物", mdiEmoticonOutline],
  ["動物・自然", mdiPineTree],
  ["食べ物", mdiFoodAppleOutline],
  ["活動", mdiBasketball],
  ["旅行", mdiTrain],
  ["もの", mdiLightbulbOutline],
  ["記号", mdiHeartOutline],
  ["旗", mdiFlagOutline],
  ["文字", mdiAlphabetical],
];
const tabs = computed(() => [
  ...(historyStamps.value.length
    ? [{ key: "recent", title: "最近使ったスタンプ", icon: mdiHistory }]
    : []),
  { key: "all", title: "すべて", icon: mdiApps },
  { key: "custom", title: "traQ", icon: traqIcon },
  ...emojiGroups.map((group, i) => ({
    key: group.category,
    title: groups[i][0],
    icon: groups[i][1],
  })),
]);
const category = ref("all");
const query = ref("");
const search = computed(() => query.value?.trim() ?? "");
const hovered = shallowRef<Stamp>();
const grid = ref<HTMLDivElement>();
const scrollTop = ref(0);
const columns = ref(10);
const loading = ref(false);
const error = ref(false);
const items = computed(() => {
  if (!open.value || loading.value || error.value) return [];
  if (search.value) return matchStamps(catalog.value, search.value);
  if (category.value === "recent") return historyStamps.value;
  if (category.value === "all") return catalog.value;
  const group = emojiGroups.find((g) => g.category === category.value);
  const names = new Set(group?.emojis ?? emojiGroups.flatMap((g) => g.emojis));
  return catalog.value.filter((s) => names.has(s.name) === !!group);
});
// 可視領域の前後も数行ずつ描画してスクロール中の画像のちらつきを防ぐ。
const startRow = computed(() => Math.max(0, Math.floor(scrollTop.value / 32) - 2));
const visible = computed(() =>
  items.value.slice(startRow.value * columns.value, (startRow.value + 11) * columns.value),
);
const preview = computed(() => hovered.value ?? (search.value ? items.value[0] : undefined));
watch(grid, (el, _, cleanup) => {
  if (!el) return;
  let frame = 0;
  const observer = new ResizeObserver(() => {
    // 列数の変更でスクロールバーの幅が変わるため、描画を次のフレームに分ける。
    cancelAnimationFrame(frame);
    frame = requestAnimationFrame(() => {
      columns.value = Math.max(1, Math.floor(el.clientWidth / 32));
    });
  });
  observer.observe(el);
  cleanup(() => {
    cancelAnimationFrame(frame);
    observer.disconnect();
  });
});
watch(items, () => {
  hovered.value = undefined;
  scrollTop.value = 0;
  if (grid.value) grid.value.scrollTop = 0;
});
async function load() {
  loading.value = true;
  error.value = false;
  try {
    await loadCatalog();
  } catch {
    error.value = true;
  } finally {
    loading.value = false;
  }
}
watch(open, (value) => {
  if (!value) return;
  query.value = "";
  hovered.value = undefined;
  scrollTop.value = 0;
  category.value = "all";
  void load().then(() => {
    if (open.value && !query.value && category.value === "all" && historyStamps.value.length)
      category.value = "recent";
  });
});
function onEnter(event: KeyboardEvent) {
  if (event.isComposing || event.keyCode === 229) {
    event.stopPropagation();
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  if (!event.repeat && items.value[0]) emit("select", items.value[0].id);
}
</script>
<style scoped>
.picker-card {
  display: flex;
  flex-direction: column;
  width: min(342px, calc(100vw - 24px));
  height: min(320px, calc(100dvh - 32px));
  border-color: var(--border);
}
.picker-card :deep(.v-input) {
  flex: none;
  margin: 8px;
}
.grid,
.message {
  flex: 1;
  min-height: 0;
  overflow: auto;
  margin: 0 4px;
  scrollbar-width: thin;
}
.message {
  display: grid;
  place-content: center;
  font-size: 13px;
  color: var(--text-muted);
}
.rows {
  display: grid;
  justify-content: center;
}
.stamp-option,
.categories button {
  border: 0;
  padding: 0;
  background: transparent;
  cursor: pointer;
  width: 32px;
  height: 32px;
  display: grid;
  place-items: center;
  flex: none;
}
.stamp-option {
  border-radius: 4px;
}
.stamp-option.first {
  background: var(--primary-soft);
  box-shadow: inset 0 0 0 1px var(--primary);
}
.stamp-option:hover,
.stamp-option:focus-visible {
  background: var(--border);
}
.preview {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 48px;
  padding: 6px 12px;
  border-top: 1px solid var(--border);
  font-size: 14px;
}
.preview span {
  overflow: auto;
  white-space: nowrap;
}
.categories {
  display: flex;
  overflow-x: auto;
  scrollbar-width: none;
  background: var(--subtle);
  padding-inline: 6px;
  flex: none;
}
.categories button {
  height: 36px;
  color: var(--text-muted);
}
.categories button:hover {
  color: var(--primary-text);
}
.categories button[aria-pressed="true"] {
  color: var(--primary-text);
  box-shadow: inset 0 -2px var(--primary);
}
</style>
