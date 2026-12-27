import { chromium } from "playwright";
import fs from "fs";
import path from "path";
import { fileURLToPath } from "url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const outDir = path.resolve(__dirname, "../../docs/walkthrough/screenshots");
const base = process.env.WALKTHROUGH_BASE_URL || "http://127.0.0.1:3000";
fs.mkdirSync(outDir, { recursive: true });

const password = "password1";

async function shot(page, name) {
  const file = path.join(outDir, `${name}.png`);
  await page.addStyleTag({ content: ".tabbar { position: static !important; }" });
  await page.screenshot({ path: file, fullPage: true });
  console.log("saved", file);
}

async function clickVisible(page, text) {
  const candidates = page.getByRole("link", { name: text });
  const count = await candidates.count();
  for (let i = 0; i < count; i += 1) {
    const item = candidates.nth(i);
    if (await item.isVisible()) {
      await item.click();
      return;
    }
  }
  const texts = page.getByText(text, { exact: true });
  const textCount = await texts.count();
  for (let i = 0; i < textCount; i += 1) {
    const item = texts.nth(i);
    if (await item.isVisible()) {
      await item.click();
      return;
    }
  }
  throw new Error(`No visible control named ${text}`);
}

async function runViewport(browser, viewport, prefix) {
  const email = `rider-${prefix}-${Date.now()}@example.com`;
  const page = await browser.newPage({ viewport });
  page.setDefaultTimeout(20000);

  await page.goto(base);
  await page.getByRole("heading", { name: "Know what your bike needs next." }).waitFor();
  await shot(page, `${prefix}-01-landing`);

  await page.goto(`${base}/signup`);
  await page.getByRole("heading", { name: "Create account" }).waitFor();
  await shot(page, `${prefix}-02-signup`);
  await page.fill('input[type="email"]', email);
  await page.fill('input[type="password"]', password);
  await page.click('button[type="submit"]');
  await page.waitForURL("**/bikes");
  await page.getByText("No bikes yet").waitFor();
  await shot(page, `${prefix}-03-empty-bikes`);

  await clickVisible(page, "Add bike");
  await page.waitForURL("**/bikes/new");
  await page.getByRole("heading", { name: "Add bike" }).waitFor();
  await shot(page, `${prefix}-04-create-bike-form`);
  await page.fill('label:has-text("Name") input', "Road");
  await page.fill('label:has-text("Brand") input', "Specialized");
  await page.fill('label:has-text("Current miles") input', "8718.3");
  await page.click('button[type="submit"]');
  await page.waitForURL(/\/bikes\/[0-9a-f-]{36}$/);
  await page.getByRole("heading", { name: "Road" }).waitFor();
  await page.getByText("Loading bike…").waitFor({ state: "hidden" });
  await page.getByText("Chain wax").waitFor();
  await shot(page, `${prefix}-05-bike-detail-new`);

  await clickVisible(page, "Catalog");
  await page.waitForURL("**/catalog");
  await page.getByText("Bar tape").waitFor();
  await shot(page, `${prefix}-06-catalog`);
  await page.fill('label:has-text("Component") input', "Chain wax");
  await page.fill('label:has-text("Miles frequency") input', "400");
  await page.click('button[type="submit"]');
  await page.getByText("Chain wax").waitFor();
  await shot(page, `${prefix}-07-catalog-updated`);

  await clickVisible(page, "Bikes");
  await page.waitForURL("**/bikes");
  await page.getByText("Loading bikes…").waitFor({ state: "hidden" });
  await page.getByRole("heading", { name: "Road" }).waitFor();
  await page.getByRole("heading", { name: "Road" }).click();
  await page.waitForURL(/\/bikes\/[0-9a-f-]{36}$/);
  await page.getByText("Loading bike…").waitFor({ state: "hidden" });
  await page.getByRole("link", { name: "Log maintenance" }).waitFor();
  await clickVisible(page, "Log maintenance");
  await page.waitForURL(/maintenance\/new/);
  await page.getByText("Loading maintenance form…").waitFor({ state: "hidden" });
  await page.locator("select").waitFor();
  await page.locator("select option[value]:not([value=''])").first().waitFor({ state: "attached" });
  await page.waitForFunction(() => {
    const input = document.querySelector('label input[type="number"]');
    return Boolean(input && input.value);
  });
  await shot(page, `${prefix}-08-log-maintenance-form`);
  await page.selectOption("select", { label: "Bar tape" });
  await page.fill('label:has-text("Miles") input', "6504.7");
  await page.fill('label:has-text("Date optional") input', "2026-11-01");
  await page.click('button[type="submit"]');
  await page.waitForURL(/\/bikes\/[0-9a-f-]{36}$/);
  await page.getByText("Loading bike…").waitFor({ state: "hidden" });
  await page.getByText("Bar tape").waitFor();
  await shot(page, `${prefix}-09-bike-detail-due`);

  await clickVisible(page, "Log maintenance");
  await page.waitForURL(/maintenance\/new/);
  await page.getByText("Loading maintenance form…").waitFor({ state: "hidden" });
  await page.locator("select").waitFor();
  await page.selectOption("select", { label: "Chain wax" });
  await page.fill('label:has-text("Miles") input', "8718.3");
  await page.click('button[type="submit"]');
  await page.waitForURL(/\/bikes\/[0-9a-f-]{36}$/);
  await page.getByText("Loading bike…").waitFor({ state: "hidden" });
  await page.getByRole("heading", { name: "Road" }).waitFor();
  await shot(page, `${prefix}-10-bike-detail-after-wax`);

  await clickVisible(page, "Update odometer");
  await page.waitForURL(/mileage/);
  await page.getByRole("heading", { name: "Update odometer" }).waitFor();
  await page.getByText("Loading odometer…").waitFor({ state: "hidden" });
  await page.waitForFunction(() => {
    const input = document.querySelector('label input[type="number"]');
    return Boolean(input && input.value);
  });
  await shot(page, `${prefix}-11-update-mileage`);
  await page.fill('label:has-text("Miles") input', "8800");
  await page.click('button[type="submit"]');
  await page.waitForURL(/\/bikes\/[0-9a-f-]{36}$/);
  await page.getByText("Loading bike…").waitFor({ state: "hidden" });
  await page.getByText("8,800").waitFor();
  await shot(page, `${prefix}-12-bike-detail-updated-miles`);

  await clickVisible(page, "History");
  await page.waitForURL(/history/);
  await page.getByText("Loading history…").waitFor({ state: "hidden" });
  await page.getByText("Bar tape").waitFor();
  await shot(page, `${prefix}-13-history`);

  await page.goto(`${base}/login`);
  await page.getByRole("heading", { name: "Log in" }).waitFor();
  await shot(page, `${prefix}-14-login`);
  await page.fill('form >> nth=0 >> input[type="email"]', email);
  await page.fill('form >> nth=0 >> input[type="password"]', password);
  await page.click('form >> nth=0 >> button[type="submit"]');
  await page.waitForURL("**/bikes");
  await page.getByRole("heading", { name: "Road" }).waitFor();
  await shot(page, `${prefix}-15-bikes-after-login`);

  await page.goto(`${base}/login`);
  await page.getByRole("heading", { name: "Login with Google" }).waitFor();
  await page.fill('form >> nth=1 >> input', `google-${prefix}-${Date.now()}@example.com`);
  await shot(page, `${prefix}-16-google-login`);
  await page.click('form >> nth=1 >> button[type="submit"]');
  await page.waitForURL("**/bikes");
  await page.getByText("No bikes yet").waitFor();
  await shot(page, `${prefix}-17-google-login-success`);

  await page.close();
}

const browser = await chromium.launch();
try {
  await runViewport(browser, { width: 1280, height: 800 }, "desktop");
  await runViewport(browser, { width: 390, height: 844 }, "phone");
} finally {
  await browser.close();
}
