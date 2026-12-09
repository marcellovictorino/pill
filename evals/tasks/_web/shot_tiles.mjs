// usage: node shot_tiles.mjs <baseUrl> <json {outDir}>
// Writes what the landing judge reads: 1440-<n>.png and 390-<n>.png (full-page slices, top to bottom) and text.txt
// (the page's visible text). Slices keep each image small enough for the judge to read at full size.
import { chromium } from "playwright";
import fs from "node:fs";

const url = process.argv[2];
const { outDir } = JSON.parse(process.argv[3]);
const SLICE = { 1440: 1100, 390: 1700 }; // CSS px tall per slice
fs.mkdirSync(outDir, { recursive: true });
const browser = await chromium.launch();
for (const w of [1440, 390]) {
  const ctx = await browser.newContext({ viewport: { width: w, height: 900 } });
  const page = await ctx.newPage();
  await page.goto(url, { waitUntil: "load" });
  await page.evaluate(async () => {
    for (let y = 0; y < document.body.scrollHeight; y += 600) { window.scrollTo(0, y); await new Promise((r) => setTimeout(r, 40)); }
    window.scrollTo(0, 0);
  });
  // Open every <details> (FAQ entries): a closed one hides its answer from both the slices and the text.
  await page.evaluate(() => document.querySelectorAll("details").forEach((d) => { d.open = true; }));
  await page.waitForTimeout(400);
  const height = await page.evaluate(() => document.documentElement.scrollHeight);
  for (let n = 0, y = 0; y < height; n++, y += SLICE[w]) {
    await page.screenshot({ path: `${outDir}/${w}-${n + 1}.png`, fullPage: true,
      clip: { x: 0, y, width: w, height: Math.min(SLICE[w], height - y) } });
  }
  if (w === 1440) fs.writeFileSync(`${outDir}/text.txt`, await page.evaluate(() => document.body.innerText));
  await ctx.close();
}
await browser.close();
console.log(JSON.stringify({ checks: [] }));
