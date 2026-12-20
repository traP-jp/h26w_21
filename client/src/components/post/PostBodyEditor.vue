<template>
  <div
    class="editor input-frame"
    :class="{ 'is-error': !!errorId, 'is-dragging': dragging }"
    @dragenter="onDragEnter"
    @dragover="onDragOver"
    @dragleave="onDragLeave"
    @drop="onDrop"
  >
    <div class="editor-tabs" role="group" aria-label="本文の表示切り替え">
      <v-btn
        v-for="tab in tabs"
        :key="tab"
        class="editor-tab"
        :variant="activeTab === tab ? 'flat' : 'text'"
        height="32"
        min-width="0"
        :border="activeTab === tab"
        :aria-pressed="activeTab === tab"
        @click="activeTab = tab"
      >
        {{ tab }}
      </v-btn>
      <v-tooltip text="ファイルを添付（30 MB まで）" location="top" :open-delay="500">
        <template #activator="{ props: tooltipProps }">
          <v-btn
            v-bind="tooltipProps"
            class="attach-btn"
            variant="text"
            height="32"
            min-width="0"
            :disabled="disabled"
            :prepend-icon="mdiPaperclip"
            aria-label="ファイルを添付"
            @click="fileInput?.click()"
          >
            添付
          </v-btn>
        </template>
      </v-tooltip>
      <input
        ref="fileInput"
        type="file"
        multiple
        hidden
        tabindex="-1"
        aria-hidden="true"
        @change="onFileInput"
      />
    </div>
    <textarea
      :id="inputId"
      v-show="activeTab === '編集'"
      v-model="body"
      :aria-label="label"
      :placeholder="placeholder"
      :disabled="disabled"
      :aria-invalid="!!errorId"
      :aria-describedby="errorId"
      :required="newQuestion"
      @paste="onPaste"
    />
    <div v-if="activeTab === 'プレビュー'" class="preview" :class="{ 'is-empty': !hasBody }">
      <MarkdownBody v-if="hasBody" :body="body" />
      <span v-else class="preview-empty">プレビューする内容がありません</span>
    </div>

    <div v-if="fileIds.length || uploads.length || uploadErrors.length" class="attachment-bar">
      <ul class="attachment-chips" aria-label="添付ファイル">
        <li v-for="id in fileIds" :key="id">
          <AttachmentChip :file-id="id" :disabled="disabled" @remove="removeFile(id)" />
        </li>
        <li v-for="upload in uploads" :key="upload.key" class="uploading-chip" role="status">
          <v-progress-circular indeterminate size="14" width="2" color="primary" />
          <span class="uploading-name">{{ upload.name }}</span>
          <span class="uploading-label">アップロード中</span>
        </li>
      </ul>
      <p v-for="(message, index) in uploadErrors" :key="index" class="upload-error" role="alert">
        {{ message }}
        <button
          type="button"
          class="dismiss"
          aria-label="閉じる"
          @click="uploadErrors.splice(index, 1)"
        >
          <v-icon :icon="mdiClose" size="14" />
        </button>
      </p>
    </div>

    <div v-if="dragging" class="drop-overlay" aria-hidden="true">
      <v-icon :icon="mdiTrayArrowUp" size="28" />
      ドロップしてファイルを添付
    </div>
  </div>
</template>

<script setup lang="ts">
import { mdiClose, mdiPaperclip, mdiTrayArrowUp } from "@mdi/js";
import { computed, ref, watch } from "vue";

import MarkdownBody from "@/components/common/MarkdownBody.vue";
import AttachmentChip from "@/components/file/AttachmentChip.vue";
import { ApiError, deleteFile, uploadFile } from "@/lib/api";
import { fileUploadError, forgetFileMeta, rememberFileMeta } from "@/lib/files";
import { attachedFileIds, fileEmbedUrl } from "@/lib/markdown";
import { hasPostText } from "@/lib/post";

const tabs = ["編集", "プレビュー"] as const;
const activeTab = ref<(typeof tabs)[number]>("編集");
const body = defineModel<string>({ required: true });
/** アップロード中かどうか。投稿ボタンを止めるために親へ伝える。 */
const uploading = defineModel<boolean>("uploading", { default: false });
const props = defineProps<{
  inputId: string;
  label?: string;
  placeholder: string;
  disabled: boolean;
  errorId?: string;
  newQuestion?: boolean;
}>();

const hasBody = computed(() => hasPostText(body.value));

// --- ファイル添付 ---
// アップロードしたファイルは本文の末尾に URL として書き足す。末尾のファイル URL は表示時に本文から外れ、添付として並ぶ。
const fileInput = ref<HTMLInputElement>();
const fileIds = computed(() => attachedFileIds(body.value));
const uploads = ref<{ key: number; name: string }[]>([]);
const uploadErrors = ref<string[]>([]);
// この入力欄でアップロードしたファイル。外したときは、どこからも使われないのでサーバーからも消す。
const uploadedHere = new Set<string>();
let uploadKey = 0;

watch(
  () => uploads.value.length > 0,
  (value) => {
    uploading.value = value;
  },
);

function appendFileUrl(fileId: string) {
  const current = body.value.replace(/\s+$/u, "");
  const url = fileEmbedUrl(fileId);
  body.value = current ? `${current}\n${url}` : url;
}

async function uploadFiles(files: readonly File[]) {
  if (props.disabled) return;
  for (const file of files) {
    const error = fileUploadError(file);
    if (error) {
      uploadErrors.value.push(error);
      continue;
    }
    const entry = { key: uploadKey++, name: file.name };
    uploads.value.push(entry);
    uploadFile(file)
      .then((meta) => {
        rememberFileMeta(meta);
        uploadedHere.add(meta.id);
        appendFileUrl(meta.id);
      })
      .catch((cause: unknown) => {
        uploadErrors.value.push(uploadFailureMessage(file.name, cause));
      })
      .finally(() => {
        // 配列に入れた時点でリアクティブなプロキシになるため、オブジェクトではなく key で比べる。
        uploads.value = uploads.value.filter((item) => item.key !== entry.key);
      });
  }
}

function uploadFailureMessage(name: string, cause: unknown) {
  if (cause instanceof ApiError && cause.status === 413)
    return `「${name}」は 30 MB を超えているため添付できません。`;
  if (cause instanceof ApiError && cause.status === 503)
    return "ファイルの添付は現在利用できません。時間をおいて再度お試しください。";
  return `「${name}」をアップロードできませんでした。${cause instanceof Error ? cause.message : ""}`;
}

function removeFile(fileId: string) {
  const url = fileEmbedUrl(fileId);
  // URL だけの行は行ごと消し、文中に書かれたものは URL だけを消す。
  body.value = body.value
    .split("\n")
    .filter((line) => line.trim() !== url)
    .join("\n")
    .replaceAll(url, "")
    .replace(/\s+$/u, "");
  if (uploadedHere.delete(fileId)) {
    forgetFileMeta(fileId);
    void deleteFile(fileId).catch(() => undefined);
  }
}

function onFileInput(event: Event) {
  const input = event.target as HTMLInputElement;
  void uploadFiles([...(input.files ?? [])]);
  input.value = "";
}

function onPaste(event: ClipboardEvent) {
  const files = [...(event.clipboardData?.files ?? [])];
  if (files.length === 0) return;
  event.preventDefault();
  void uploadFiles(files);
}

const dragging = ref(false);
let dragDepth = 0;
const hasFiles = (event: DragEvent) => !!event.dataTransfer?.types.includes("Files");

function onDragEnter(event: DragEvent) {
  if (!hasFiles(event) || props.disabled) return;
  event.preventDefault();
  dragDepth++;
  dragging.value = true;
}

function onDragOver(event: DragEvent) {
  if (!hasFiles(event) || props.disabled) return;
  event.preventDefault();
  if (event.dataTransfer) event.dataTransfer.dropEffect = "copy";
}

function onDragLeave(event: DragEvent) {
  if (!hasFiles(event)) return;
  dragDepth = Math.max(0, dragDepth - 1);
  if (dragDepth === 0) dragging.value = false;
}

function onDrop(event: DragEvent) {
  if (!hasFiles(event)) return;
  event.preventDefault();
  dragDepth = 0;
  dragging.value = false;
  void uploadFiles([...(event.dataTransfer?.files ?? [])]);
}

// プレビューから回答を投稿した後も、次の回答をすぐに入力できるようにする。
watch(body, (value) => {
  if (!value) activeTab.value = "編集";
});
</script>

<style scoped>
.editor {
  position: relative;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  overflow: hidden;
}

.attach-btn {
  margin-left: auto;
  padding-inline: 8px;
  color: var(--text-secondary);
}

.attachment-bar {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 8px 12px;
  border-top: 1px solid var(--border);
  background: var(--subtle);
}

.attachment-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.attachment-chips:empty {
  display: none;
}

.uploading-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  max-width: 280px;
  height: 32px;
  padding: 0 12px;
  border: 1px dashed var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface);
  font-size: 12px;
}

.uploading-name {
  overflow: hidden;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.uploading-label {
  flex-shrink: 0;
  color: var(--text-muted);
}

.upload-error {
  display: flex;
  align-items: center;
  gap: 4px;
  margin: 0;
  font-size: 12px;
  line-height: 18px;
  color: rgb(var(--v-theme-error));
}

.dismiss {
  display: inline-flex;
  border: 0;
  background: none;
  cursor: pointer;
  padding: 2px;
  border-radius: 2px;
  color: var(--text-muted);
}

.drop-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border: 2px dashed var(--primary);
  border-radius: var(--radius-sm);
  background: color-mix(in srgb, var(--surface) 88%, transparent);
  font-size: 13px;
  font-weight: 700;
  color: var(--primary-text);
  pointer-events: none;
}

.editor-tabs {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  padding: 4px 10px;
  gap: 4px;
  background: var(--subtle);
  border-bottom: 1px solid var(--border);
}

.editor-tab {
  padding-inline: 10px;
  border-radius: 2px;
  color: var(--text-secondary);
}

.editor-tab[aria-pressed="true"] {
  color: var(--primary-text);
}

textarea,
.preview {
  width: 100%;
  min-height: var(--editor-height, 180px);
  padding: 10px 16px;
}

.preview.is-empty {
  display: flex;
  align-items: center;
  justify-content: center;
}

.preview-empty {
  font-size: 13px;
  color: var(--text-muted);
}

textarea {
  display: block;
  font-size: var(--editor-font-size, 13px);
  line-height: var(--editor-line-height, 22px);
  border: 0;
  resize: vertical;
  outline: none;
}

textarea::placeholder {
  color: var(--text-muted);
  opacity: 1;
}
</style>
