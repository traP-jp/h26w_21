export const MAX_TITLE_LENGTH = 120;
export const MAX_BODY_LENGTH = 20_000;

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

const dateFormat = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
});

export function formatPostDate(createdAt: string) {
  return dateFormat.format(new Date(createdAt));
}
