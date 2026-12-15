<template>
  <form
    class="post-form"
    :class="{ 'is-reply': isReply, 'is-creating': creating }"
    novalidate
    @submit.prevent="emit('submit')"
  >
    <slot />

    <PostField v-slot="{ id }" :label="isReply ? undefined : '本文'" :required="creating">
      <PostBodyEditor
        v-model="body"
        :input-id="id"
        :error-id="invalid ? errorId : undefined"
        :label="isReply ? '回答本文' : undefined"
        :placeholder="placeholder"
        :disabled="saving"
        :new-question="creating"
      />
    </PostField>

    <p v-if="error" :id="errorId" class="text-error error-message" role="alert">
      {{ error }}
    </p>
    <div class="actions">
      <v-btn v-if="!isReply" variant="text" height="40" :disabled="saving" @click="emit('cancel')">
        キャンセル
      </v-btn>
      <v-btn
        type="submit"
        variant="flat"
        color="primary"
        height="40"
        :loading="saving"
        :disabled="disabled"
      >
        {{ submitLabels[mode] }}
      </v-btn>
    </div>
  </form>
</template>

<script setup lang="ts">
import { computed, useId } from "vue";

import PostBodyEditor from "./PostBodyEditor.vue";
import PostField from "./PostField.vue";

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
}>();
const body = defineModel<string>({ required: true });
const emit = defineEmits<{ submit: []; cancel: [] }>();

const isReply = computed(() => props.mode === "reply");
const creating = computed(() => props.mode === "create-question");
const errorId = useId();
</script>

<style scoped>
.post-form {
  display: flex;
  flex-direction: column;
  gap: var(--form-gap, 20px);
}

.is-creating {
  --category-width: 272px;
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
  gap: 8px;
  flex-wrap: wrap;
}

@media (max-width: 359.98px) {
  .actions .v-btn {
    padding-inline: 8px;
  }
}
</style>
