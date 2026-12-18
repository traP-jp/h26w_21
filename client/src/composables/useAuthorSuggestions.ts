import { getAuthors } from "../lib/api";
import { validPostText } from "../lib/post";
import { MAX_TAG_LENGTH, normalizeAuthor } from "../lib/question";
import type { MemberProfile } from "../types/question";
import { useSuggestions, type SuggestionWatchOptions } from "./useSuggestions";

export function useAuthorSuggestions(input: () => string, options?: SuggestionWatchOptions) {
  return useSuggestions<MemberProfile>(
    input,
    {
      normalize: normalizeAuthor,
      allowEmpty: false,
      immediateFirstFetch: false,
      validate: (query) => validPostText(query, MAX_TAG_LENGTH),
      fetch: (query, signal) => getAuthors({ query }, signal),
    },
    options,
  );
}
