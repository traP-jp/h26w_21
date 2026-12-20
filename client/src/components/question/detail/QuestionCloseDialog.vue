<template>
  <v-dialog v-model="open" max-width="520" :persistent="closing">
    <v-card class="dialog-card" border>
      <div class="dialog-header">
        <h2 class="dialog-title">質問を閉じる</h2>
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

      <form :id="formId" class="dialog-form" @submit.prevent="confirm">
        <FormField v-slot="{ id }" label="お礼のコメント" required :counter="counter">
          <v-textarea
            :id="id"
            v-model="thanks"
            :disabled="closing"
            :error-messages="thanksError"
            placeholder="回答してくれた人へのお礼や、どう解決したか（しなかったか）を書きましょう"
            rows="4"
            auto-grow
            max-rows="10"
            hide-details="auto"
            autofocus
          />
          <div class="templates">
            <button
              v-for="text in TEMPLATES"
              :key="text"
              type="button"
              class="template"
              :disabled="closing"
              @click="insertTemplate(text)"
            >
              <template v-for="(part, i) in splitStamps(text)" :key="i">
                <img
                  v-if="'stamp' in part"
                  class="template-stamp"
                  :src="stampImageUrl(part.stamp.id)"
                  :alt="`:${part.stamp.name}:`"
                  :title="`:${part.stamp.name}:`"
                />
                <template v-else>{{ part.text }}</template>
              </template>
            </button>
          </div>
        </FormField>
      </form>

      <p class="dialog-desc">
        コメントは回答として投稿されます。一度閉じた質問は再開できませんが、閉じたあとも回答の投稿や編集・リアクションはできます。
      </p>

      <p v-if="error" role="alert" class="text-error error-text">{{ error }}</p>

      <div class="dialog-actions">
        <v-btn variant="text" height="40" :disabled="closing" @click="open = false">
          キャンセル
        </v-btn>
        <v-btn
          type="submit"
          :form="formId"
          color="primary"
          variant="flat"
          height="40"
          :loading="closing"
          :disabled="!canConfirm"
        >
          お礼を投稿して閉じる
        </v-btn>
      </div>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { mdiClose } from "@mdi/js";
import { computed, ref, useId, watch } from "vue";

import FormField from "@/components/common/FormField.vue";
import { hasPostText, MAX_BODY_LENGTH, postTextLength } from "@/lib/post";
import { loadCatalog, splitStamps, stampImageUrl } from "@/lib/stamps";

// よく使う書き出し。押すとコメント欄の先頭に入る。
// スタンプは本番の traQ にあるもの。一覧に無い環境（モックなど）では、ボタンでも本文でも文字のまま表示される。
const TEMPLATES = [
  "解決しました！ありがとうございました :thanks-nya:",
  "自己解決しました :itsumo-sumanai-nya:",
];

const open = defineModel<boolean>({ required: true });
const props = defineProps<{
  closing: boolean;
  error?: string;
}>();

const emit = defineEmits<{ confirm: [thanks: string] }>();

const formId = useId();
// ダイアログを閉じても書きかけのコメントは残す。
const thanks = ref("");
const touched = ref(false);
const length = computed(() => postTextLength(thanks.value));
const counter = computed(
  () => `${length.value.toLocaleString("ja-JP")} / ${MAX_BODY_LENGTH.toLocaleString("ja-JP")}`,
);
const thanksError = computed(() => {
  if (length.value > MAX_BODY_LENGTH)
    return `${MAX_BODY_LENGTH.toLocaleString("ja-JP")}文字以内で入力してください。`;
  if (touched.value && !hasPostText(thanks.value)) return "お礼のコメントを入力してください。";
  return "";
});
const canConfirm = computed(
  () => !props.closing && hasPostText(thanks.value) && length.value <= MAX_BODY_LENGTH,
);

watch(
  open,
  (value) => {
    if (value) void loadCatalog().catch(() => undefined);
  },
  { immediate: true },
);

function insertTemplate(text: string) {
  touched.value = true;
  thanks.value = thanks.value.trim() ? `${text}\n${thanks.value}` : text;
}

function confirm() {
  touched.value = true;
  if (canConfirm.value) emit("confirm", thanks.value);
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
}

.templates {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 8px;
}

.template {
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 9999px;
  background: var(--surface);
  font-size: 12px;
  line-height: 18px;
  color: var(--text-secondary);
  cursor: pointer;
}

.template-stamp {
  width: 18px;
  height: 18px;
  margin-left: 2px;
  vertical-align: top;
}

.template:hover:not(:disabled) {
  border-color: var(--primary-border);
  color: var(--primary-text);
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
