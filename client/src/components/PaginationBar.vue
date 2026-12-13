<template>
  <div class="pagination">
    <p class="pagination-summary">
      <template v-if="total > 0">
        全 {{ total }} 件中 {{ rangeStart }}-{{ rangeEnd }} 件を表示
      </template>
      <template v-else>全 0 件</template>
    </p>

    <v-pagination
      v-if="totalPages > 1"
      v-model="page"
      :length="totalPages"
      :disabled="disabled"
      :total-visible="5"
      border
      variant="flat"
      color="surface"
      active-color="primary-soft"
      ellipsis="…"
      :prev-icon="mdiChevronLeft"
      :next-icon="mdiChevronRight"
      class="pagination-controls"
    />
  </div>
</template>

<script setup lang="ts">
import { mdiChevronLeft, mdiChevronRight } from "@mdi/js";
import { computed } from "vue";

const props = defineProps<{
  disabled: boolean;
  pageSize: number;
  total: number;
}>();

const page = defineModel<number>("page", { required: true });

const totalPages = computed(() => Math.ceil(props.total / props.pageSize));
const rangeStart = computed(() => (page.value - 1) * props.pageSize + 1);
const rangeEnd = computed(() => Math.min(page.value * props.pageSize, props.total));
</script>

<style scoped>
.pagination {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 42px;
}

.pagination-summary {
  margin: 0;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
}

.pagination-controls :deep(.v-pagination__list) {
  gap: 6px;
}

.pagination-controls :deep(.v-pagination__item),
.pagination-controls :deep(.v-pagination__prev),
.pagination-controls :deep(.v-pagination__next) {
  margin: 0;
}

.pagination-controls :deep(.v-btn) {
  min-width: 32px;
  width: auto;
  height: 32px;
  padding-inline: 6px;
  font-size: 13px;
}

.pagination-controls
  :deep(.v-pagination__item:not(.v-pagination__item--is-active) .v-btn:not(.v-btn--disabled)),
.pagination-controls :deep(.v-pagination__prev .v-btn),
.pagination-controls :deep(.v-pagination__next .v-btn) {
  color: var(--text-secondary);
}

.pagination-controls :deep(.v-btn .v-icon) {
  font-size: 18px;
}

.pagination-controls :deep(.v-pagination__item--is-active .v-btn) {
  border-color: var(--primary-border);
  font-weight: 700;
}

/* Vuetify の .bg-surface / .v-btn--disabled と overlay の競合による黒ずみや白っぽさを抑える */
.pagination-controls
  :deep(.v-pagination__item--is-active .v-btn:not(:hover):not(:focus-visible) > .v-btn__overlay),
.pagination-controls :deep(.v-btn--disabled > .v-btn__overlay) {
  opacity: 0;
}

.pagination-controls :deep(.v-pagination__prev .v-btn--disabled),
.pagination-controls :deep(.v-pagination__next .v-btn--disabled) {
  opacity: 0.4;
}

.pagination-controls :deep(.v-pagination__item .v-btn--disabled) {
  border-color: transparent;
  background-color: transparent;
  color: var(--text-muted);
}
</style>
