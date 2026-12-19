<template>
  <form
    class="post-form"
    :class="{ 'is-reply': isReply, 'is-creating': creating }"
    novalidate
    @submit.prevent="!uploading && emit('submit')"
  >
    <slot />

    <FormField
      v-slot="{ id }"
      :label="isReply ? undefined : '本文'"
      :required="creating"
      :counter="bodyCounter"
    >
      <PostBodyEditor
        v-model="body"
        v-model:uploading="uploading"
        :input-id="id"
        :error-id="invalid ? errorId : undefined"
        :label="isReply ? '回答本文' : undefined"
        :placeholder="placeholder"
        :disabled="saving"
        :new-question="creating"
      />
    </FormField>

    <p v-if="error" :id="errorId" class="text-error error-message" role="alert">
      {{ error }}
    </p>
    <div class="actions">
      <v-btn v-if="!isReply" variant="text" height="40" :disabled="saving" @click="emit('cancel')">
        キャンセル
      </v-btn>
      <v-btn
        v-if="isReply && canClose"
        variant="flat"
        color="subtle"
        height="40"
        :prepend-icon="mdiCheckCircleOutline"
        :loading="closing"
        :disabled="saving || closing"
        class="close-question-btn"
        @click="emit('close')"
      >
        質問を閉じる
      </v-btn>
      <v-btn
        type="submit"
        variant="flat"
        color="primary"
        height="40"
        :loading="saving"
        :disabled="disabled || uploading"
      >
        {{ submitLabels[mode] }}
      </v-btn>
    </div>
  </form>
</template>

<script setup lang="ts">
import { mdiCheckCircleOutline } from "@mdi/js";
import { computed, ref, useId } from "vue";

import FormField from "@/components/common/FormField.vue";
import { MAX_BODY_LENGTH, postTextLength } from "@/lib/post";

import PostBodyEditor from "./PostBodyEditor.vue";

const submitLabels = {
  "create-question": "質問を投稿する",
  edit: "変更を保存",
  reply: "回答を投稿する",
} as const;

const props = defineProps<{
  mode: keyof typeof submitLabels;
  placeholder: string;
  saving: boolean;
  disabled: boolean;
  invalid: boolean;
  error: string;
  canClose?: boolean;
  closing?: boolean;
}>();
const body = defineModel<string>({ required: true });
const emit = defineEmits<{ submit: []; cancel: []; close: [] }>();

const isReply = computed(() => props.mode === "reply");
const creating = computed(() => props.mode === "create-question");
const errorId = useId();
// 添付のアップロードが終わるまでは送らない（URL が本文に入る前に投稿されるのを防ぐ）。
const uploading = ref(false);
const bodyCounter = computed(
  () =>
    `${postTextLength(body.value).toLocaleString("ja-JP")} / ${MAX_BODY_LENGTH.toLocaleString("ja-JP")}`,
);
</script>

<style scoped>
.post-form {
  display: flex;
  flex-direction: column;
  gap: var(--form-gap, 20px);
}

.is-creating {
  --editor-height: clamp(140px, 23dvh, 240px);
  --form-gap: 16px;
  --editor-font-size: 14px;
  --editor-line-height: 24px;
}

.is-reply {
  --form-gap: 12px;
  --editor-height: 140px;
}

.error-message {
  margin: 0;
  overflow-wrap: anywhere;
}

.actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  flex-wrap: wrap;
}

.close-question-btn {
  color: var(--text);
}

@media (max-width: 359.98px) {
  .actions .v-btn {
    padding-inline: 8px;
  }
}
</style>
