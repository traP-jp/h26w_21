// traQ のアイコンは image-proxy（traPtitech/image-proxy）経由で、表示サイズに縮小した WebP を取得する。
const IMAGE_PROXY_ORIGIN = "https://image-proxy.trap.jp";

/** 等倍だと高解像度の画面で粗く見えるため、表示サイズの 2 倍で取得する。 */
export function userIconUrl(traqId: string, size: number) {
  const url = new URL(`/icon/${encodeURIComponent(traqId)}`, IMAGE_PROXY_ORIGIN);
  const fetchSize = String(Math.ceil(size * 2));
  url.searchParams.set("width", fetchSize);
  url.searchParams.set("height", fetchSize);
  url.searchParams.set("format", "webp");
  return url.toString();
}

export function userInitial(traqId: string) {
  return traqId.slice(0, 1).toUpperCase();
}
