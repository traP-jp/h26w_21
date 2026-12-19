<template>
  <v-dialog v-model="open" max-width="520" :persistent="saving">
    <v-card class="dialog-card" border>
      <div class="dialog-header">
        <h2 class="dialog-title">表示情報を変更</h2>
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
          :counter="`${nameLength} / ${MAX_DISPLAY_NAME_LENGTH} 文字`"
        >
          <v-text-field
            :id="id"
            v-model="draftName"
            :disabled="saving"
            :error-messages="nameError"
            hide-details="auto"
            autofocus
          />
          <p class="helper-text">変更すると過去の投稿にも現在の表示名が反映されます。</p>
        </FormField>

        <FormField
          v-slot="{ id }"
          label="自己紹介"
          :counter="`${bioLength} / ${MAX_BIO_LENGTH} 文字`"
        >
          <v-textarea
            :id="id"
            v-model="draftBio"
            :disabled="saving"
            :error-messages="draftBioError"
            placeholder="どんなことを知りたいか、どんなことなら教えられるかなど"
            rows="4"
            auto-grow
            max-rows="12"
            hide-details="auto"
          />
          <p class="helper-text">Markdown で書けます。</p>
        </FormField>

        <p v-if="submitError" role="alert" class="submit-error">{{ submitError }}</p>

        <div class="actions">
          <v-btn variant="text" height="40" :disabled="saving" @click="open = false">
            キャンセル
          </v-btn>
          <v-btn
            type="submit"
            color="primary"
            variant="flat"
            height="40"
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
import {
  bioError,
  displayNameError,
  MAX_BIO_LENGTH,
  MAX_DISPLAY_NAME_LENGTH,
  postTextLength,
} from "@/lib/post";

const open = defineModel<boolean>({ required: true });
const { me, updateProfile } = useMe();

const draftName = ref("");
const draftBio = ref("");
const saving = ref(false);
const submitError = ref("");

watch(open, (isOpen) => {
  if (isOpen) {
    draftName.value = me.value?.displayName ?? "";
    draftBio.value = me.value?.bio ?? "";
    submitError.value = "";
  }
});

const nameLength = computed(() => postTextLength(draftName.value));
const bioLength = computed(() => postTextLength(draftBio.value));
const nameError = computed(() =>
  draftName.value !== "" || me.value ? displayNameError(draftName.value) : "",
);
const draftBioError = computed(() => bioError(draftBio.value));

// 変えた項目だけを送る。
const changes = computed(() => ({
  ...(draftName.value !== (me.value?.displayName ?? "") && { displayName: draftName.value }),
  ...(draftBio.value !== (me.value?.bio ?? "") && { bio: draftBio.value }),
}));
const canSubmit = computed(
  () =>
    !saving.value &&
    !nameError.value &&
    !draftBioError.value &&
    Object.keys(changes.value).length > 0,
);

async function submit() {
  if (!canSubmit.value) return;
  saving.value = true;
  submitError.value = "";
  try {
    await updateProfile(changes.value);
    open.value = false;
  } catch (cause) {
    submitError.value = cause instanceof Error ? cause.message : "表示情報の変更に失敗しました。";
  } finally {
    saving.value = false;
  }
}
</script>

<style scoped>
.dialog-card {
  gap: 16px;
  padding: 24px;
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
  gap: 16px;
}

.helper-text {
  margin: 0;
  font-size: 12px;
  line-height: 18px;
  color: var(--text-muted);
}

.submit-error {
  margin: 0;
  font-size: 12px;
  line-height: 18px;
  color: rgb(var(--v-theme-error));
}

.actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
