<template>
  <v-dialog
    v-model="open"
    :aria-label="title"
    :persistent="locked"
    :close-on-back="locked || closeOnBack"
    scrim="#101828"
    :opacity="0.45"
  >
    <template v-if="$slots.activator" #activator="{ props }">
      <slot name="activator" :props="props" />
    </template>
    <v-card :key="session" border class="post-dialog-card">
      <div class="dialog-header">
        <h2 class="dialog-title">{{ title }}</h2>
        <v-btn
          icon
          variant="text"
          size="28"
          rounded="sm"
          aria-label="閉じる"
          :disabled="locked"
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
import { computed, provide, ref, watch } from "vue";

import { postSavingKey } from "../composables/usePostEditor";

const open = defineModel<boolean>({ required: true });
const props = withDefaults(
  defineProps<{ title: string; busy?: boolean; closeOnBack?: boolean }>(),
  {
    closeOnBack: true,
  },
);
const saving = ref(false);
provide(postSavingKey, saving);
const locked = computed(() => saving.value || props.busy);

// 閉じるアニメーション中は内容を残し、途中で開き直した場合もフォームを新しくする。
const session = ref(0);
watch(open, (value) => {
  if (value) session.value++;
});
</script>

<style scoped>
.post-dialog-card {
  gap: 20px;
  padding: 24px;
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
