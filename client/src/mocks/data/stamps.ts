import icons from "./twemoji.json";

const stampIds = [
  "56bc4c03-1650-4c1a-8db3-879cf11c14be",
  "c502c794-b5d3-4816-a5a1-1584a32c2102",
  "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d",
];
export const stampData = Object.entries(icons).map(([name, svg], i) => ({
  name,
  id: stampIds[i] ?? "00000000-0000-4000-8000-" + String(i).padStart(12, "0"),
  svg,
}));
