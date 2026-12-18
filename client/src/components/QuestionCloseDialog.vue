<template>
  <v-dialog v-model="open" max-width="440" :persistent="closing">
    <v-card class="dialog-card" border>
      <div class="dialog-header">
        <h2 class="dialog-title">質問を閉じますか？</h2>
        <v-btn
          icon
          variant="text"
          size="28"
          rounded="sm"
          aria-label="閉じる"
          :disabled="closing"
          class="close-btn"
          @click="open = false"
        >
          <v-icon :icon="mdiClose" size="18" />
        </v-btn>
      </div>

      <p class="dialog-desc">
        一度閉じた質問は再開できません。閉じたあとも、回答の投稿や編集・リアクションは引き続き行えます。
      </p>

      <p v-if="error" role="alert" class="text-error error-text">{{ error }}</p>

      <div class="dialog-actions">
        <v-btn variant="text" height="38" :disabled="closing" @click="open = false">
          キャンセル
        </v-btn>
        <v-btn
          color="primary"
          variant="flat"
          height="38"
          :loading="closing"
          @click="emit('confirm')"
        >
          質問を閉じる
        </v-btn>
      </div>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { mdiClose } from "@mdi/js";

const open = defineModel<boolean>({ required: true });
defineProps<{
  closing: boolean;
  error?: string;
}>();

const emit = defineEmits<{ confirm: [] }>();
</script>

<style scoped>
.dialog-card {
  gap: 16px;
  padding: 22px 24px;
  border-color: var(--border);
}

.dialog-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.dialog-title {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  line-height: 24px;
}

.close-btn {
  color: var(--text-muted);
}

.dialog-desc {
  margin: 0;
  font-size: 13px;
  line-height: 21px;
  color: var(--text-secondary);
}

.error-text {
  margin: 0;
  font-size: 13px;
}

.dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding-top: 4px;
}
</style>
