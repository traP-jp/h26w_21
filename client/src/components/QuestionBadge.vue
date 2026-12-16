<template>
  <span class="badge" :class="`is-${type}`">
    <slot />
  </span>
</template>

<script setup lang="ts">
defineProps<{
  type: "open" | "closed" | "unanswered" | "category";
}>();
</script>

<style scoped>
.badge {
  display: inline-flex;
  align-items: center;
  height: 22px;
  padding-inline: 8px;
  border-radius: var(--radius-sm);
  font-size: 11px;
  line-height: 16px;
  font-weight: 700;
  white-space: nowrap;
}

.badge.is-open {
  background-color: var(--primary-soft);
  color: var(--primary);
}

.badge.is-unanswered {
  background-color: var(--unanswered-bg);
  color: var(--unanswered-text);
}

.badge.is-closed {
  background-color: var(--subtle);
  color: var(--text-muted);
}

.badge.is-category {
  background-color: var(--subtle);
  color: var(--text-secondary);
  font-weight: 500;
}
</style>
