<template>
  <div class="search-wrapper">
    <form role="search" class="search-form" @submit.prevent="submitSearch">
      <div class="search-box input-frame" :class="{ 'is-error': !!searchError }">
        <v-icon :icon="mdiMagnify" size="18" :color="focused ? 'primary' : 'muted'" />

        <input
          v-model="input"
          type="search"
          class="search-input"
          placeholder="質問を検索"
          aria-label="質問を検索"
          :aria-invalid="!!searchError"
          :aria-describedby="searchError ? errorId : undefined"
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
          @click="clearSearch"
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
            :tags="appliedTags"
            :author="appliedAuthor"
            @close="filterMenuOpen = false"
            @apply="applyFilters"
          />
        </v-menu>
      </div>
    </form>

    <p v-if="searchError" :id="errorId" role="alert" class="search-error">
      {{ searchError }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { mdiClose, mdiMagnify, mdiTune } from "@mdi/js";
import { computed, ref, useId, watch } from "vue";
import { type LocationQueryRaw, useRoute, useRouter } from "vue-router";

import { hasPostText, postTextLength } from "@/lib/post";
import {
  DEFAULT_QUESTION_TAB,
  MAX_SEARCH_LENGTH,
  parseQuestionTab,
  type QuestionTab,
} from "@/lib/question";
import {
  parseQuestionSearchQuery,
  updateQuestionSearch,
  withQuestionTags,
} from "@/lib/questionRoutes";
import type { Category } from "@/types/question";

import SearchFilterPanel from "./SearchFilterPanel.vue";

const route = useRoute();
const router = useRouter();

const errorId = useId();

const homeQuery = computed(() => (route.name === "home" ? route.query : {}));
const appliedQuery = computed(() => parseQuestionSearchQuery(homeQuery.value));
const appliedTab = computed(() =>
  route.name === "home" ? parseQuestionTab(route.query.tab) : DEFAULT_QUESTION_TAB,
);
const appliedText = computed(() => appliedQuery.value.query ?? "");
const appliedCategory = computed(() => appliedQuery.value.category);
const appliedTags = computed(() => appliedQuery.value.tags);
const appliedAuthor = computed(() => appliedQuery.value.author ?? "");

const activeFilterCount = computed(
  () =>
    (appliedTab.value === DEFAULT_QUESTION_TAB ? 0 : 1) +
    (appliedCategory.value ? 1 : 0) +
    (appliedTags.value.length > 0 ? 1 : 0) +
    (appliedAuthor.value ? 1 : 0),
);

const input = ref(appliedText.value);
const focused = ref(false);
const composing = ref(false);
const filterMenuOpen = ref(false);

const normalizedSearchText = computed(() => {
  const trimmed = input.value.trim();
  return hasPostText(trimmed) ? trimmed : "";
});
const searchError = computed(() => {
  const value = normalizedSearchText.value;
  if (!value) return "";
  return postTextLength(value) > MAX_SEARCH_LENGTH
    ? `${MAX_SEARCH_LENGTH}文字以内で入力してください。`
    : "";
});

watch(appliedText, (text) => {
  input.value = text;
});

function navigateHome(query: LocationQueryRaw) {
  const location = { name: "home", query };
  if (route.name !== "home") {
    void router.push(location);
  } else {
    void router.replace(location);
  }
}

function submitSearch() {
  if (composing.value || searchError.value) return;
  const value = normalizedSearchText.value;
  if (route.name === "home" && value === appliedText.value) return;
  navigateHome(updateQuestionSearch(homeQuery.value, { query: value }));
}

function clearSearch() {
  input.value = "";
  if (appliedText.value) navigateHome(updateQuestionSearch(homeQuery.value, { query: "" }));
}

function applyFilters({
  tags,
  ...filters
}: {
  tab?: QuestionTab;
  category?: Category;
  tags: string[];
  author?: string;
}) {
  filterMenuOpen.value = false;
  navigateHome(withQuestionTags({ ...homeQuery.value, ...filters }, tags));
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
  gap: 4px;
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
  color: var(--primary-text);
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
