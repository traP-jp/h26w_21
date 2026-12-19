<template>
  <v-dialog v-model="open" max-width="440" :persistent="saving">
    <v-card class="dialog-card" border>
      <div class="dialog-header">
        <h2 class="dialog-title">表示名を変更</h2>
        <v-btn
          icon
          variant="text"
          size="28"
          rounded="sm"
          aria-label="閉じる"
          :disabled="saving"
          class="close-btn"
          @click="open = false"
        >
          <v-icon :icon="mdiClose" size="18" />
        </v-btn>
      </div>

      <form class="dialog-form" @submit.prevent="submit">
        <FormField
          v-slot="{ id }"
          label="表示名"
          :counter="`${charCount} / ${MAX_DISPLAY_NAME_LENGTH} 文字`"
        >
          <v-text-field
            :id="id"
            v-model="draft"
            :disabled="saving"
            :error-messages="validationError || submitError"
            hide-details="auto"
            autofocus
          />
          <p class="helper-text">変更すると過去の投稿にも現在の表示名が反映されます。</p>
        </FormField>

        <div class="actions">
          <v-btn variant="text" height="38" :disabled="saving" @click="open = false">
            キャンセル
          </v-btn>
          <v-btn
            type="submit"
            color="primary"
            variant="flat"
            height="38"
            :loading="saving"
            :disabled="!canSubmit"
          >
            保存
          </v-btn>
        </div>
      </form>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { mdiClose } from "@mdi/js";
import { computed, ref, watch } from "vue";

import FormField from "@/components/common/FormField.vue";
import { useMe } from "@/composables/useMe";
import { displayNameError, MAX_DISPLAY_NAME_LENGTH, postTextLength } from "@/lib/post";

const open = defineModel<boolean>({ required: true });
const { me, updateDisplayName } = useMe();

const draft = ref("");
const saving = ref(false);
const submitError = ref("");

watch(open, (isOpen) => {
  if (isOpen) {
    draft.value = me.value?.displayName ?? "";
    submitError.value = "";
  }
});

const charCount = computed(() => postTextLength(draft.value));
const validationError = computed(() =>
  draft.value !== "" || me.value ? displayNameError(draft.value) : "",
);
const canSubmit = computed(
  () => !saving.value && !validationError.value && draft.value !== (me.value?.displayName ?? ""),
);

async function submit() {
  if (!canSubmit.value) return;
  saving.value = true;
  submitError.value = "";
  try {
    await updateDisplayName(draft.value);
    open.value = false;
  } catch (cause) {
    submitError.value = cause instanceof Error ? cause.message : "表示名の変更に失敗しました。";
  } finally {
    saving.value = false;
  }
}
</script>

<style scoped>
.dialog-card {
  gap: 18px;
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

.dialog-form {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.helper-text {
  margin: 0;
  font-size: 12px;
  line-height: 18px;
  color: var(--text-muted);
}

.actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
