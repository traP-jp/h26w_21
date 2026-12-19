import type { components } from "@/gen/api-types";
import { MAX_FILE_SIZE } from "@/lib/files";

import { SEEDED_IMAGE_ID, SEEDED_LOG_ID, viewer } from "./questions";

type FileMeta = components["schemas"]["FileMeta"];
type MemberProfile = components["schemas"]["MemberProfile"];

export { MAX_FILE_SIZE };

// アップロードされたファイル。メタデータと本体を ID ごとに持つ。
export const mockFiles = new Map<string, { meta: Omit<FileMeta, "permissions">; blob: Blob }>();

export function addMockFile(
  blob: Blob,
  name: string,
  uploader: MemberProfile = viewer,
  id: string = crypto.randomUUID(),
  createdAt = new Date().toISOString(),
) {
  const meta = {
    id,
    name,
    mime: blob.type || "application/octet-stream",
    size: blob.size,
    uploader,
    createdAt,
  };
  mockFiles.set(id, { meta, blob });
  return meta;
}

export function fileMeta(id: string): FileMeta | undefined {
  const file = mockFiles.get(id);
  if (!file) return;
  return { ...file.meta, permissions: { canDelete: file.meta.uploader.traqId === viewer.traqId } };
}

// 質問 42 に最初から添付しておくファイル。
const seededImage = new Blob(
  [
    `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="360" viewBox="0 0 640 360">
  <rect width="640" height="360" fill="#272b30"/>
  <text x="32" y="64" fill="#8bd5ff" font-family="monospace" font-size="20">NeoShowcase / app-logs</text>
  <text x="32" y="120" fill="#ebf0f5" font-family="monospace" font-size="18">listening on 127.0.0.1:8080</text>
  <text x="32" y="160" fill="#ff8a80" font-family="monospace" font-size="18">health check failed: 502 Bad Gateway</text>
  <text x="32" y="200" fill="#ff8a80" font-family="monospace" font-size="18">health check failed: 502 Bad Gateway</text>
</svg>`,
  ],
  { type: "image/svg+xml" },
);
const seededLog = new Blob(
  [
    "2026-12-12T09:28:01Z listening on 127.0.0.1:8080\n2026-12-12T09:28:31Z health check failed: 502 Bad Gateway\n",
  ],
  { type: "text/plain" },
);
addMockFile(
  seededImage,
  "neoshowcase-logs.svg",
  viewer,
  SEEDED_IMAGE_ID,
  "2026-12-12T09:29:00.000000Z",
);
addMockFile(seededLog, "server.log", viewer, SEEDED_LOG_ID, "2026-12-12T09:29:00.000000Z");
