<template>
  <v-chip
    size="small"
    variant="flat"
    border
    :color="type === 'status' ? 'subtle' : 'background'"
    class="badge"
    :class="`is-${type}`"
  >
    <slot />
  </v-chip>
</template>

<script setup lang="ts">
defineProps<{
  type: "status" | "category";
}>();
</script>

<style scoped>
.badge {
  height: 24px;
  padding-inline: 8px;
  font-weight: 500;
  line-height: 1;
}

.badge.is-status {
  border-color: var(--border-card);
  color: var(--text);
}

.badge.is-category {
  color: var(--text-secondary);
}
</style>
