/**
 * 仮実装: スタンプの UUID・名前・絵文字の対応表。
 *
 * OpenAPI 0.2.0 には traQ スタンプ一覧・画像取得 API が未定義であり、
 * docs/backend-api.md でも実在する traQ スタンプとの照合は保留事項となっているため、
 * 暫定的にプリセットをハードコードしている。
 *
 * TODO: traQ スタンプ一覧・画像取得 API との連携時に実データへ置き換える。
 */
export interface StampMeta {
  stampId: string;
  name: string;
  emoji: string;
}

/**
 * 仮プリセット一覧。
 * - 先頭 2 件 (thumbsup, pray) は OpenAPI / 仕様書のサンプル UUID
 * - 残り 4 件 (tada, eyes, sparkles, fire) はダミー UUID であり、実在する traQ スタンプとの対応は未保証
 */
export const PRESET_STAMPS: readonly StampMeta[] = [
  { stampId: "56bc4c03-1650-4c1a-8db3-879cf11c14be", name: "thumbsup", emoji: "👍" },
  { stampId: "c502c794-b5d3-4816-a5a1-1584a32c2102", name: "pray", emoji: "🙏" },
  { stampId: "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d", name: "tada", emoji: "🎉" },
  { stampId: "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e", name: "eyes", emoji: "👀" },
  { stampId: "c3d4e5f6-a7b8-4c9d-0e1f-2a3b4c5d6e7f", name: "sparkles", emoji: "✨" },
  { stampId: "d4e5f6a7-b8c9-4d0e-1f2a-3b4c5d6e7f80", name: "fire", emoji: "🔥" },
];

const stampMap = new Map(PRESET_STAMPS.map((stamp) => [stamp.stampId, stamp]));

/** プリセット外の UUID は 🏷️ と先頭 8 文字にフォールバックする。 */
export function findStampMeta(stampId: string): StampMeta {
  const normalized = stampId.toLowerCase();
  return (
    stampMap.get(normalized) ?? {
      stampId: normalized,
      name: normalized.slice(0, 8),
      emoji: "🏷️",
    }
  );
}
