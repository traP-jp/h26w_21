import { setupWorker } from "msw/browser";

import { fileHandlers } from "./handlers/files";
import { questionDetailHandlers } from "./handlers/questionDetail";
import { questionHandlers } from "./handlers/questions";

export const worker = setupWorker(...questionHandlers, ...questionDetailHandlers, ...fileHandlers);
