import { setupWorker } from "msw/browser";

import { questionDetailHandlers } from "./handlers/questionDetail";
import { questionHandlers } from "./handlers/questions";

export const worker = setupWorker(...questionHandlers, ...questionDetailHandlers);
