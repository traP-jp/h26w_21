<template>
  <v-menu
    v-model="open"
    :transition="false"
    :close-on-content-click="false"
    location="top end"
    :offset="8"
  >
    <template #activator="{ props: menuProps }">
      <slot name="activator" :props="menuProps" />
    </template>

    <v-card class="tag-edit-card" border elevation="8">
      <div class="popover-header">
        <h3 class="popover-title">タグを編集</h3>
        <v-btn
          icon
          variant="text"
          size="26"
          rounded="sm"
          aria-label="閉じる"
          :disabled="saving"
          class="close-btn"
          @click="open = false"
        >
          <v-icon :icon="mdiClose" size="16" />
        </v-btn>
      </div>

      <form class="popover-form" @submit.prevent="submit">
        <QuestionTagInput
          inline
          v-model="draftTags"
          v-model:input-error="tagInputError"
          :input-id="inputId"
          :disabled="saving || !!disabled"
          :active="open"
          :error-message="tagsError || saveError"
        />

        <div class="popover-footer">
          <span class="hint">最大{{ MAX_TAG_COUNT }}件</span>
          <v-btn variant="text" size="small" :disabled="saving" @click="open = false">
            キャンセル
          </v-btn>
          <v-btn
            type="submit"
            color="primary"
            variant="flat"
            size="small"
            :loading="saving"
            :disabled="!canSubmit"
          >
            保存
          </v-btn>
        </div>
      </form>
    </v-card>
  </v-menu>
</template>

<script setup lang="ts">
import { mdiClose } from "@mdi/js";
import { computed, ref, useId, watch } from "vue";

import { MAX_TAG_COUNT, questionTagsError, sameTags } from "../lib/question";
import QuestionTagInput from "./QuestionTagInput.vue";

const props = defineProps<{
  tags: readonly string[];
  disabled?: boolean;
  save: (tags: string[]) => Promise<void>;
}>();

const open = defineModel<boolean>("open", { default: false });

const inputId = useId();
const draftTags = ref<string[]>([...props.tags]);
const tagInputError = ref("");
const saving = ref(false);
const saveError = ref("");

watch(open, (isOpen) => {
  if (isOpen) {
    draftTags.value = [...props.tags];
    tagInputError.value = "";
    saveError.value = "";
  }
});

const tagsError = computed(() => questionTagsError(draftTags.value));
const canSubmit = computed(
  () =>
    !saving.value &&
    !props.disabled &&
    !tagInputError.value &&
    !tagsError.value &&
    !sameTags(draftTags.value, props.tags),
);

async function submit() {
  if (!canSubmit.value) return;
  saving.value = true;
  saveError.value = "";
  try {
    await props.save(draftTags.value);
    open.value = false;
  } catch (cause) {
    saveError.value = cause instanceof Error ? cause.message : "タグの更新に失敗しました。";
  } finally {
    saving.value = false;
  }
}
</script>

<style scoped>
.tag-edit-card {
  width: min(424px, calc(100vw - 24px));
  padding: 18px 19px;
  border-color: var(--border);
}

.popover-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.popover-title {
  margin: 0;
  font-size: 14px;
  font-weight: 700;
  line-height: 20px;
}

.close-btn {
  color: var(--text-muted);
}

.popover-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.hint {
  margin-right: auto;
  font-size: 12px;
  line-height: 16px;
  color: var(--text-muted);
}

.popover-footer {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 6px;
}
</style>
