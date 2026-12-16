<template>
  <v-menu v-model="open" :close-on-content-click="false" location="top end" :offset="6">
    <template #activator="{ props: menuProps }">
      <slot name="activator" :props="menuProps" />
    </template>

    <v-card class="picker-card" border elevation="6">
      <v-text-field
        v-model="query"
        placeholder="スタンプを検索"
        :prepend-inner-icon="mdiMagnify"
        hide-details
        single-line
        autofocus
      />
      <div class="stamp-grid" role="list" aria-label="スタンプ候補">
        <button
          v-for="stamp in filteredStamps"
          :key="stamp.stampId"
          type="button"
          class="stamp-option"
          :title="`:${stamp.name}:`"
          :aria-label="`:${stamp.name}:`"
          @click="selectStamp(stamp.stampId)"
        >
          <span aria-hidden="true">{{ stamp.emoji }}</span>
        </button>
      </div>
      <p v-if="filteredStamps.length === 0" class="empty-stamps">一致するスタンプがありません</p>
    </v-card>
  </v-menu>
</template>

<script setup lang="ts">
import { mdiMagnify } from "@mdi/js";
import { computed, ref, watch } from "vue";

import { PRESET_STAMPS } from "../lib/stamps";

const open = defineModel<boolean>("open", { default: false });
const emit = defineEmits<{ select: [stampId: string] }>();

const query = ref("");
watch(open, (value) => {
  if (value) query.value = "";
});

const filteredStamps = computed(() => {
  const needle = query.value.trim().toLowerCase();
  if (!needle) return PRESET_STAMPS;
  return PRESET_STAMPS.filter((stamp) => stamp.name.includes(needle));
});

function selectStamp(stampId: string) {
  open.value = false;
  emit("select", stampId);
}
</script>

<style scoped>
.picker-card {
  width: 244px;
  padding: 10px;
  border-color: var(--border);
}

.stamp-grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 4px;
  margin-top: 8px;
}

.stamp-option {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 34px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  font-size: 18px;
  cursor: pointer;
}

.stamp-option:hover {
  background-color: var(--subtle);
}

.empty-stamps {
  margin: 8px 0 2px;
  font-size: 12px;
  text-align: center;
  color: var(--text-muted);
}
</style>
