import { chromium } from "playwright";
import fs from "fs";
import path from "path";

const base = "http://127.0.0.1:18080";
const auth = { username: "admin", password: "demo" };
const outDir = path.resolve("/opt/cursor/artifacts");
fs.mkdirSync(outDir, { recursive: true });

const pages = [
  ["dashboard", "/"],
  ["runs-list", "/runs"],
  ["run-success", "/runs/3"],
  ["run-failed", "/runs/4"],
  ["repo-edit", "/repos/1/edit"],
  ["host-edit", "/hosts/1/edit"],
  ["llm-edit", "/llm-providers/1/edit"],
  ["settings", "/settings"],
];

const widths = [1280, 375];

const browser = await chromium.launch();
const context = await browser.newContext({ httpCredentials: auth });
const page = await context.newPage();

for (const [slug, p] of pages) {
  for (const w of widths) {
    await page.setViewportSize({ width: w, height: w < 500 ? 1200 : 900 });
    await page.goto(base + p, { waitUntil: "networkidle" });
    await page.screenshot({
      path: path.join(outDir, `${slug}-${w}.png`),
      fullPage: true,
    });
    console.log("saved", slug, w);
  }
}

await browser.close();