import { readFile, writeFile } from "node:fs/promises";

const generatedFile = new URL("../src/gen/api-types.ts", import.meta.url);
const source = await readFile(generatedFile, "utf8");
const localized = source.replace(/^([ \t]*(?:\/\*\*|\*) )Format: /gm, "$1形式 ");
await writeFile(generatedFile, localized);
