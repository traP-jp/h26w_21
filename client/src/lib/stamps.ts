import { computed, shallowRef } from "vue";

import { apiBase, getStamps, type Stamp } from "./api";
export type { Stamp } from "./api";

export const catalog = shallowRef<Stamp[]>([]);
const byId = computed(() => new Map(catalog.value.map((s) => [s.id, s])));
const byName = computed(() => new Map(catalog.value.map((s) => [s.name, s])));
export function stampName(id: string) {
  return byId.value.get(id)?.name ?? id.slice(0, 8);
}
export function stampByName(name: string) {
  return byName.value.get(name);
}
export function stampImageUrl(id: string) {
  return `${apiBase}/api/stamps/${encodeURIComponent(id)}/image`;
}
export type TextOrStamp = { text: string } | { stamp: Stamp };
/** 文中の `:名前:` のうち、一覧にあるスタンプだけを切り出す。一覧に無い名前は文字のまま残す。 */
export function splitStamps(text: string): TextOrStamp[] {
  const parts: TextOrStamp[] = [];
  let rest = 0;
  for (const match of text.matchAll(/:([\w-]{1,32}):/g)) {
    const stamp = stampByName(match[1]!);
    if (!stamp) continue;
    if (match.index > rest) parts.push({ text: text.slice(rest, match.index) });
    parts.push({ stamp });
    rest = match.index + match[0].length;
  }
  if (rest < text.length) parts.push({ text: text.slice(rest) });
  return parts;
}
let pending: Promise<void> | undefined;
let expires = 0;
export function loadCatalog() {
  if (Date.now() < expires) return Promise.resolve();
  pending ??= getStamps()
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
