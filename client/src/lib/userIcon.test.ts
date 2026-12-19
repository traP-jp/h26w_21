import { expect, test } from "vite-plus/test";

import { userIconUrl, userInitial } from "./userIcon";

test("image-proxy から表示サイズの 2 倍の WebP を取得する URL を作る", () => {
  expect(userIconUrl("traP_newbie", 24)).toBe(
    "https://image-proxy.trap.jp/icon/traP_newbie?width=48&height=48&format=webp",
  );
  expect(userIconUrl("a/b", 20)).toContain("/icon/a%2Fb?");
  expect(userInitial("kitsne")).toBe("K");
});
