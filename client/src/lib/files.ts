import {
  mdiFileDocumentOutline,
  mdiFileImageOutline,
  mdiFileMusicOutline,
  mdiFileOutline,
  mdiFilePdfBox,
  mdiFileVideoOutline,
  mdiFolderZipOutline,
} from "@mdi/js";

import { type FileMeta, getFileMeta } from "./api";

export const MAX_FILE_SIZE = 30 * 1024 * 1024;

// 同じファイルが複数の投稿に出てきても、メタデータは一度だけ取りにいく。失敗したものは次に表示するときに取り直す。
const metaCache = new Map<string, Promise<FileMeta>>();

export function loadFileMeta(fileId: string) {
  let pending = metaCache.get(fileId);
  if (!pending) {
    pending = getFileMeta(fileId);
    metaCache.set(fileId, pending);
    pending.catch(() => metaCache.delete(fileId));
  }
  return pending;
}

/** アップロードした直後など、メタデータがすでにわかっているときに入れておく。 */
export function rememberFileMeta(meta: FileMeta) {
  metaCache.set(meta.id, Promise.resolve(meta));
}

export function forgetFileMeta(fileId: string) {
  metaCache.delete(fileId);
}

export function isImageFile(mime: string) {
  return mime.startsWith("image/");
}

export function fileIcon(mime: string) {
  if (isImageFile(mime)) return mdiFileImageOutline;
  if (mime.startsWith("video/")) return mdiFileVideoOutline;
  if (mime.startsWith("audio/")) return mdiFileMusicOutline;
  if (mime === "application/pdf") return mdiFilePdfBox;
  if (/zip|compressed|x-tar|gzip|x-7z/.test(mime)) return mdiFolderZipOutline;
  if (mime.startsWith("text/") || /json|xml|markdown/.test(mime)) return mdiFileDocumentOutline;
  return mdiFileOutline;
}

const sizeUnits = ["B", "KB", "MB", "GB"];

export function formatFileSize(bytes: number) {
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < sizeUnits.length - 1) {
    value /= 1024;
    unit++;
  }
  const digits = unit === 0 || value >= 10 ? 0 : 1;
  return `${value.toFixed(digits)} ${sizeUnits[unit]}`;
}

/** アップロード前に弾けるものを確かめ、問題があれば文言を返す。 */
export function fileUploadError(file: File) {
  if (file.size === 0) return `「${file.name}」は空のファイルのため添付できません。`;
  if (file.size > MAX_FILE_SIZE) return `「${file.name}」は 30 MB を超えているため添付できません。`;
  return "";
}
