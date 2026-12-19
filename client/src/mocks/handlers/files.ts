import { HttpResponse, http } from "msw/http";

import { apiBase } from "@/lib/api";
import { addMockFile, fileMeta, MAX_FILE_SIZE, mockFiles } from "@/mocks/data/files";
import { viewer } from "@/mocks/data/questions";

import { type Schemas, forbidden, invalid } from "./common";

const UUID_PATTERN = /^[\da-f]{8}-[\da-f]{4}-[\da-f]{4}-[\da-f]{4}-[\da-f]{12}$/i;

function fileError(status: number, message: string) {
  return HttpResponse.json<Schemas["ApiError"]>({ message }, { status });
}
const fileMissing = () => fileError(404, "ファイルが見つかりません。");

// 形式が正しくなければ 400、なければ 404 を返し、あれば小文字に正規化した ID を返す。
function findFileId(value: unknown) {
  if (typeof value !== "string" || !UUID_PATTERN.test(value)) return invalid();
  const id = value.toLowerCase();
  return mockFiles.has(id) ? id : fileMissing();
}

export const fileHandlers = [
  http.post(`${apiBase}/api/files`, async ({ request }) => {
    if (!request.headers.get("Content-Type")?.startsWith("multipart/form-data")) return invalid();
    let form: FormData;
    try {
      form = await request.formData();
    } catch {
      return invalid();
    }
    const keys = [...form.keys()];
    const file = form.get("file");
    if (keys.length !== 1 || keys[0] !== "file" || !(file instanceof File)) return invalid();
    if (file.size === 0) return invalid();
    if (file.size > MAX_FILE_SIZE) return fileError(413, "ファイルが大きすぎます。");
    const name = file.name.split(/[/\\]/).pop()?.trim() ?? "";
    if (!name || name === "." || name === "..") return invalid();
    const meta = addMockFile(file, name);
    return HttpResponse.json<Schemas["FileMeta"]>(
      { ...meta, permissions: { canDelete: true } },
      { status: 201 },
    );
  }),

  http.get(`${apiBase}/api/files/:id/meta`, ({ params }) => {
    const id = findFileId(params.id);
    if (id instanceof Response) return id;
    return HttpResponse.json<Schemas["FileMeta"]>(fileMeta(id));
  }),

  http.get(`${apiBase}/api/files/:id`, ({ params }) => {
    const id = findFileId(params.id);
    if (id instanceof Response) return id;
    const { meta, blob } = mockFiles.get(id)!;
    return new HttpResponse(blob, {
      headers: {
        "Content-Type": meta.mime,
        "Content-Disposition": `attachment; filename*=utf-8''${encodeURIComponent(meta.name)}`,
      },
    });
  }),

  http.delete(`${apiBase}/api/files/:id`, ({ params }) => {
    const id = findFileId(params.id);
    if (id instanceof Response) return id;
    if (mockFiles.get(id)!.meta.uploader.traqId !== viewer.traqId) return forbidden();
    mockFiles.delete(id);
    return new HttpResponse(null, { status: 204 });
  }),
];
