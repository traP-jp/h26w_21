<template>
  <div class="search-wrapper">
    <form role="search" class="search-form" @submit.prevent="submitFullText">
      <div class="search-box" :class="{ 'is-focused': focused, 'is-error': !!fullTextError }">
        <v-icon :icon="mdiMagnify" size="18" :color="focused ? 'primary' : 'muted'" />

        <input
          v-model="input"
          type="search"
          class="search-input"
          placeholder="質問を検索"
          aria-label="質問を検索"
          :aria-invalid="!!fullTextError"
          :aria-describedby="fullTextError ? errorId : undefined"
          @focus="focused = true"
          @blur="
            focused = false;
            composing = false;
          "
          @compositionstart="composing = true"
          @compositionend="composing = false"
        />

        <v-btn
          v-if="input"
          icon
          variant="text"
          size="24"
          rounded="sm"
          aria-label="検索語をクリア"
          class="clear-btn"
          @click="clearFullText"
        >
          <v-icon :icon="mdiClose" size="16" />
        </v-btn>

        <span class="box-divider" aria-hidden="true" />

        <v-menu
          v-model="filterMenuOpen"
          :close-on-content-click="false"
          location="bottom end"
          :offset="8"
        >
          <template #activator="{ props: menuProps }">
            <v-badge
              :model-value="activeFilterCount > 0"
              :content="activeFilterCount"
              color="primary"
              bordered
              class="filter-badge"
            >
              <button
                v-bind="menuProps"
                type="button"
                class="filter-btn"
                :class="{ 'is-active': activeFilterCount > 0 || filterMenuOpen }"
                aria-label="絞り込み条件を開く"
              >
                <v-icon
                  :icon="mdiTune"
                  size="16"
                  :color="activeFilterCount > 0 ? 'primary' : 'secondary'"
                />
                <span>絞り込み</span>
              </button>
            </v-badge>
          </template>

          <SearchFilterPanel
            :open="filterMenuOpen"
            :tab="appliedTab"
            :category="appliedCategory"
            :tag="appliedTag"
            :author="appliedAuthor"
            @close="filterMenuOpen = false"
            @apply="applyFilters"
          />
        </v-menu>
      </div>
    </form>

    <p v-if="fullTextError" :id="errorId" role="alert" class="search-error">
      {{ fullTextError }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { mdiClose, mdiMagnify, mdiTune } from "@mdi/js";
import { computed, ref, useId, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import { hasPostText, postTextLength } from "../lib/post";
import { QUESTION_TABS, MAX_SEARCH_LENGTH, type QuestionTab } from "../lib/question";
import { parseQuestionSearchQuery } from "../lib/questionRoutes";
import type { Category } from "../types/question";
import SearchFilterPanel from "./SearchFilterPanel.vue";

const route = useRoute();
const router = useRouter();

const errorId = useId();

const appliedQuery = computed(() =>
  route.name === "home" ? parseQuestionSearchQuery(route.query) : {},
);
const appliedTab = computed(() =>
  route.name === "home"
    ? (QUESTION_TABS.find((item) => item.value === route.query.tab)?.value ?? "all")
    : "all",
);
const appliedFullText = computed(() => appliedQuery.value.fullText ?? "");
const appliedCategory = computed(() => appliedQuery.value.category);
const appliedTag = computed(() => appliedQuery.value.tag ?? "");
const appliedAuthor = computed(() => appliedQuery.value.author ?? "");

const activeFilterCount = computed(
  () =>
    (appliedTab.value === "all" ? 0 : 1) +
    (appliedCategory.value ? 1 : 0) +
    (appliedTag.value ? 1 : 0) +
    (appliedAuthor.value ? 1 : 0),
);

const input = ref(appliedFullText.value);
const focused = ref(false);
const composing = ref(false);
const filterMenuOpen = ref(false);

const normalizedFullText = computed(() => {
  const trimmed = input.value.trim();
  return hasPostText(trimmed) ? trimmed : "";
});
const fullTextError = computed(() => {
  const value = normalizedFullText.value;
  if (!value) return "";
  return postTextLength(value) > MAX_SEARCH_LENGTH
    ? `${MAX_SEARCH_LENGTH}文字以内で入力してください。`
    : "";
});

watch(appliedFullText, (value) => {
  input.value = value;
});

function navigateHome(nextQuery: Record<string, string | undefined>) {
  const baseQuery = route.name === "home" ? { ...route.query } : {};
  const location = { name: "home", query: { ...baseQuery, ...nextQuery } };
  if (route.name !== "home") {
    void router.push(location);
  } else {
    void router.replace(location);
  }
}

function submitFullText() {
  if (composing.value || fullTextError.value) return;
  const value = normalizedFullText.value;
  if (route.name === "home" && value === appliedFullText.value) return;
  navigateHome({ fullText: value || undefined });
}

function clearFullText() {
  input.value = "";
  if (route.name === "home" && appliedFullText.value) {
    navigateHome({ fullText: undefined });
  }
}

function applyFilters(filters: {
  tab?: QuestionTab;
  category?: Category;
  tag?: string;
  author?: string;
}) {
  filterMenuOpen.value = false;
  navigateHome(filters);
}
</script>

<style scoped>
.search-wrapper {
  position: relative;
  width: 100%;
}

.search-form {
  width: 100%;
}

.search-box {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 40px;
  padding: 4px 6px 4px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background-color: var(--surface);
  transition: border-color 0.15s ease;
}

.search-box.is-focused {
  border-color: var(--primary);
  box-shadow: inset 0 0 0 0.5px var(--primary);
}

.search-box.is-error {
  border-color: rgb(var(--v-theme-error));
}

.search-input {
  flex: 1 1 0%;
  min-width: 0;
  height: 100%;
  border: 0;
  outline: 0;
  background: transparent;
  font-size: 13px;
  line-height: 18px;
  color: var(--text);
}

.search-input::placeholder {
  color: var(--text-muted);
  opacity: 1;
}

/* ブラウザ標準の type="search" クリアボタンは自前ボタンに統一するため隠す */
.search-input::-webkit-search-cancel-button {
  display: none;
}

.clear-btn {
  color: var(--text-muted);
  flex-shrink: 0;
}

.box-divider {
  width: 1px;
  height: 20px;
  flex-shrink: 0;
  background-color: var(--border);
}

.filter-badge {
  flex-shrink: 0;
}

.filter-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  width: 89px;
  height: 28px;
  padding-inline: 10px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  font-size: 12px;
  font-weight: 500;
  line-height: 16px;
  color: var(--text-secondary);
  cursor: pointer;
  white-space: nowrap;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.filter-btn:hover {
  background-color: var(--subtle);
}

.filter-btn.is-active {
  background-color: var(--primary-soft);
  color: var(--primary);
  box-shadow: inset 0 0 0 1px var(--primary-border);
}

.search-error {
  position: absolute;
  top: 44px;
  left: 0;
  margin: 0;
  font-size: 12px;
  line-height: 16px;
  color: rgb(var(--v-theme-error));
}
</style>
