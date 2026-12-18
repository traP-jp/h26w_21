import { computed, inject, ref, type InjectionKey, type Ref } from "vue";

import { hasPostText, MAX_BODY_LENGTH, postTextLength } from "../lib/post";

export const postSavingKey: InjectionKey<Ref<boolean>> = Symbol("postSaving");
export const postDirtyKey: InjectionKey<Ref<boolean>> = Symbol("postDirty");

export function usePostEditor(canSubmit: () => boolean, initialBody?: string) {
  const body = ref(initialBody ?? "");
  // ダイアログ内では閉じる操作と同じ状態を参照し、回答投稿では独立して管理する。
  const saving = inject(postSavingKey, () => ref(false), true);
  const error = ref("");
  const bodyError = computed(() => {
    if (postTextLength(body.value) > MAX_BODY_LENGTH)
      return `本文は${MAX_BODY_LENGTH.toLocaleString("ja-JP")}文字以内で入力してください。`;
    if ((initialBody !== undefined || body.value) && !hasPostText(body.value))
      return "本文を入力してください。";
    return "";
  });

  const disabled = computed(() => saving.value || !body.value || !!bodyError.value || !canSubmit());
  const formProps = computed(() => ({
    disabled: disabled.value,
    invalid: !!bodyError.value,
    error: bodyError.value || error.value,
    saving: saving.value,
  }));

  async function save<T>(send: () => Promise<T>) {
    if (disabled.value) return;
    saving.value = true;
    error.value = "";
    try {
      return await send();
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : "保存に失敗しました。";
    } finally {
      saving.value = false;
    }
  }

  return { body, saving, formProps, save };
}
