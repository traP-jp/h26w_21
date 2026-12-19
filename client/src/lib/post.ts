export const MAX_TITLE_LENGTH = 120;
export const MAX_BODY_LENGTH = 20_000;
export const MAX_DISPLAY_NAME_LENGTH = 32;
export const MAX_BIO_LENGTH = 1000;

export function hasPostText(text: string) {
  return /\P{White_Space}/u.test(text);
}

export function postTextLength(text: string) {
  return Array.from(text).length;
}

export function validPostText(text: string, maxLength: number) {
  return hasPostText(text) && postTextLength(text) <= maxLength;
}

export function questionTitleError(title: string) {
  return validPostText(title, MAX_TITLE_LENGTH)
    ? ""
    : `タイトルは空白以外を含む${MAX_TITLE_LENGTH}文字以内で入力してください。`;
}

export function displayNameError(name: string) {
  return validPostText(name, MAX_DISPLAY_NAME_LENGTH)
    ? ""
    : `表示名は空白以外を含む${MAX_DISPLAY_NAME_LENGTH}文字以内で入力してください。`;
}

export function bioError(bio: string) {
  return postTextLength(bio) <= MAX_BIO_LENGTH
    ? ""
    : `自己紹介は${MAX_BIO_LENGTH}文字以内で入力してください。`;
}

const dateFormat = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
});

const shortDateFormat = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

export function formatPostDate(createdAt: string) {
  return dateFormat.format(new Date(createdAt));
}

export function formatRelativeOrDate(iso: string, nowMs = Date.now()) {
  const date = new Date(iso);
  const diffMs = nowMs - date.getTime();
  if (diffMs >= 0 && diffMs < 24 * 60 * 60 * 1000) {
    const minutes = Math.floor(diffMs / 60_000);
    if (minutes < 1) return "たった今";
    if (minutes < 60) return `${minutes}分前`;
    return `${Math.floor(minutes / 60)}時間前`;
  }
  return shortDateFormat.format(date);
}
