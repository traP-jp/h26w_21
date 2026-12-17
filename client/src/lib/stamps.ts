import { computed, shallowRef } from "vue";

import { getStamps, ApiError, type Stamp } from "./api";
export type { Stamp } from "./api";

export const catalog = shallowRef<Stamp[]>([]);
const byId = computed(() => new Map(catalog.value.map((s) => [s.id, s])));
export function stampEmoji(id: string) {
  return byId.value.get(id)?.emoji;
}
export function stampName(id: string) {
  return byId.value.get(id)?.name ?? id.slice(0, 8);
}
let pending: Promise<void> | undefined;
let expires = 0;
export function loadCatalog() {
  if (Date.now() < expires) return Promise.resolve();
  pending ??= getStamps()
    .catch((error: unknown) => {
      if (!(error instanceof ApiError) || error.status !== 404) throw error;
      return fallbackStamps;
    })
    .then((items) => {
      catalog.value = items;
      expires = Date.now() + 300000;
    })
    .finally(() => {
      pending = undefined;
    });
  return pending;
}
export function matchStamps(items: Stamp[], input: string) {
  const q = input.trim().toLowerCase();
  if (!q) return items;
  const exact: Stamp[] = [],
    prefix: Stamp[] = [],
    partial: Stamp[] = [];
  for (const item of items) {
    const name = item.name.toLowerCase();
    if (name === q) exact.push(item);
    else if (name.startsWith(q)) prefix.push(item);
    else if (name.includes(q)) partial.push(item);
  }
  return [...exact, ...prefix, ...partial];
}

const key = "chiebukuro.stampHistory";
function readHistory(): string[] {
  try {
    const value: unknown = JSON.parse(localStorage.getItem(key) ?? "[]");
    return Array.isArray(value) ? value.filter((id) => typeof id === "string").slice(0, 50) : [];
  } catch {
    return [];
  }
}
const recent = shallowRef(readHistory());
export const historyStamps = computed(() => recent.value.flatMap((id) => byId.value.get(id) ?? []));
export function rememberStamp(id: string) {
  recent.value = [id, ...recent.value.filter((s) => s !== id)].slice(0, 50);
  try {
    localStorage.setItem(key, JSON.stringify(recent.value));
  } catch {
    /* 保存できない場合はタブ内だけで履歴を保持する。 */
  }
}

// 一覧 API のない環境では従来の回答用プリセットを維持する。
const fallbackStamps: Stamp[] = [
  { id: "56bc4c03-1650-4c1a-8db3-879cf11c14be", name: "thumbsup", emoji: "👍" },
  { id: "c502c794-b5d3-4816-a5a1-1584a32c2102", name: "pray", emoji: "🙏" },
  { id: "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d", name: "tada", emoji: "🎉" },
  { id: "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e", name: "eyes", emoji: "👀" },
  { id: "c3d4e5f6-a7b8-4c9d-0e1f-2a3b4c5d6e7f", name: "sparkles", emoji: "✨" },
  { id: "d4e5f6a7-b8c9-4d0e-1f2a-3b4c5d6e7f80", name: "fire", emoji: "🔥" },
];
