import { setupWorker } from "msw/browser";

import { questionHandlers } from "./handlers/questions";

export const worker = setupWorker(...questionHandlers);
