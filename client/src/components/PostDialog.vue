<template>
  <v-dialog v-model="open" :aria-label="title" :persistent="saving">
    <template v-if="$slots.activator" #activator="{ props }">
      <slot name="activator" :props="props" />
    </template>
    <v-card border class="post-dialog-card">
      <div class="dialog-header">
        <h2 class="dialog-title">{{ title }}</h2>
        <v-btn
          icon
          variant="text"
          size="28"
          rounded="sm"
          aria-label="閉じる"
          :disabled="saving"
          class="close-button"
          @click="open = false"
        >
          <v-icon :icon="mdiClose" size="18" />
        </v-btn>
      </div>

      <slot />
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { mdiClose } from "@mdi/js";

const open = defineModel<boolean>({ required: true });
defineProps<{ title: string; saving: boolean }>();
</script>

<style scoped>
.post-dialog-card {
  gap: 20px;
  padding: 24px;
  box-shadow:
    0 14px 36px rgba(15, 23, 42, 0.13),
    0 3px 8px rgba(15, 23, 42, 0.07);
}

.dialog-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.dialog-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  line-height: 28px;
}

.close-button {
  color: var(--text-muted);
}

@media (max-width: 599.98px) {
  .post-dialog-card {
    padding: 16px;
    gap: 16px;
  }
}
</style>
