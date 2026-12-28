import type { Page } from "@playwright/test";

import { test, expect } from "../_fixtures";
import { deleteFinancialAssets } from "../helpers/financial-asset";
import { createNomuraCsv, sbiCsv } from "./financial-asset.spec.data";

const today = new Date().toLocaleDateString("sv-SE", {
  timeZone: "Asia/Tokyo",
});

// clean up even when the test failed, so that a retry starts without holdings
test.afterEach(async ({ baseURL }) => {
  await deleteFinancialAssets(baseURL!);
});

test("test financial asset function", async ({ page }) => {
  test.slow();

  // === no holdings ===
  await page.goto("/", { waitUntil: "domcontentloaded" });
  await expect(page.getByText("No holdings yet.")).toBeVisible();
  await page.goto("/financial-asset", { waitUntil: "domcontentloaded" });
  await expect(page.getByText("No holdings yet.")).toBeVisible();

  // === import ===
  await clickToNavigate(page, "Import", "/financial-asset/import");
  await expect(page.getByText("No Item")).toBeVisible();

  // a file other than a holdings CSV is rejected
  await selectCsv(page, "a,b\n1,2\n");
  await expect(page.getByRole("alert")).toContainText("not a holdings CSV");

  await selectCsv(page, createNomuraCsv(today));
  await expect(page.getByText("￥345,000", { exact: true })).toBeVisible();
  await expect(page.locator("[data-test-id='dp-input']")).toHaveValue(today);
  await executeImport(page);
  await checkRow(page, "Nomura", [today, "3"]);

  await selectCsv(page, sbiCsv);
  await expect(page.getByText("￥115,000", { exact: true })).toBeVisible();
  await executeImport(page);
  await checkRow(page, "SBI", ["2"]);

  // === holdings ===
  await clickToNavigate(page, "Holdings", "/financial-asset/holdings");
  await checkSummary(page, "￥460,000", "+￥80,000 (+21.1%)");
  await checkRow(page, "テスト食品", ["0001", "100", "1,200", "￥120,000"]);
  await checkRow(page, "テスト電機", ["0002", "200", "450", "-￥10,000"]);
  await checkRow(page, "テスト上場投信", ["0003", "10", "2,500", "￥25,000"]);
  await checkRow(page, "テストファンド", ["150,000", "15,000", "￥225,000"]);

  // === edit ===
  await clickToNavigate(page, "Edit", "/financial-asset/holdings/edit");
  await rowOf(page, "テストファンド").locator(".iconify").click();

  const form = page.locator("form");
  const price = form.getByLabel("Price");
  const details = form.locator("tbody tr");
  await expect(price).toHaveValue("15000");
  await expect(details).toHaveCount(2);

  // one account cannot have the same deposit twice
  const growth = details.first();
  await expect(growth.locator("select")).toHaveValue("nisa_growth");
  await growth.locator("select").selectOption("nisa_tsumitate");
  await expect(form.getByText("Duplicated")).toHaveCount(2);
  await expect(form.getByRole("button", { name: "Execute" })).toBeDisabled();

  await growth.locator("select").selectOption("specific");
  await growth.locator("input").nth(0).fill("200000");
  await growth.locator("input").nth(1).fill("11000");
  await price.fill("16000");
  await price.blur();
  await form.getByRole("button", { name: "Execute" }).click();
  await closeCompletedDialog(page);
  await expect(form).toHaveCount(0);
  const edited = ["250,000", "11,200", "16,000", "￥400,000", "+￥120,000"];
  await checkRow(page, "テストファンド", edited);

  // === the edit is reflected ===
  const valuation = "￥635,000";
  const profitLoss = "+￥135,000 (+27.0%)";

  await page
    .getByRole("main")
    .getByRole("link", { name: "Holdings" })
    .click();
  await page.waitForURL("**/financial-asset/holdings");
  await checkSummary(page, valuation, profitLoss);
  await checkRow(page, "テストファンド", edited);

  // dashboard
  await page.goto("/financial-asset", { waitUntil: "domcontentloaded" });
  await checkSummary(page, valuation, profitLoss);
  await expect(page.locator("canvas")).toHaveCount(2);

  // home
  await page.goto("/", { waitUntil: "domcontentloaded" });
  await checkSummary(page, valuation, profitLoss);

  // mobile home
  await page.goto("/m", { waitUntil: "domcontentloaded" });
  await checkSummary(page, valuation, profitLoss);

  // mobile dashboard
  await page.goto("/m/financial-asset", { waitUntil: "domcontentloaded" });
  await checkSummary(page, valuation, profitLoss);
  await expect(page.locator("canvas")).toHaveCount(2);

  // mobile holdings
  await clickToNavigate(page, "Holdings", "/m/financial-asset/holdings");
  await checkSummary(page, valuation, profitLoss);
  await checkRow(page, "テストファンド", ["￥400,000", "+￥120,000"]);

  // === delete ===
  await page.goto("/financial-asset/import", { waitUntil: "domcontentloaded" });
  for (const account of ["Nomura", "SBI"]) {
    await rowOf(page, account).locator(".iconify").click();
    await expect(
      page.getByText(`Confirm deletion of the import: ${account}`)
    ).toBeVisible();
    await page.getByRole("button", { name: "Yes" }).click();
    await closeCompletedDialog(page);
    await expect(rowOf(page, account)).toHaveCount(0);
  }
  await expect(page.getByText("No Item")).toBeVisible();
});

const rowOf = (page: Page, text: string) =>
  page
    .locator("tbody tr")
    .filter({ has: page.getByRole("cell", { name: text, exact: true }) });

const checkRow = async (page: Page, name: string, texts: string[]) => {
  for (const text of texts) {
    await expect(rowOf(page, name)).toContainText(text);
  }
};

const checkSummary = async (
  page: Page,
  valuation: string,
  profitLoss: string
) => {
  await expect(page.locator("dt:text-is('Valuation') + dd")).toHaveText(
    valuation
  );
  await expect(page.locator("dt:text-is('Profit / Loss') + dd")).toHaveText(
    profitLoss
  );
};

const clickToNavigate = async (page: Page, button: string, path: string) => {
  await page.getByRole("button", { name: button, exact: true }).click();
  await page.waitForURL(`**${path}`);
};

const selectCsv = async (page: Page, csv: string) => {
  await page.locator("input[type='file']").setInputFiles({
    name: "holdings.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(csv),
  });
};

const executeImport = async (page: Page) => {
  await page.getByRole("button", { name: "Import", exact: true }).click();
  await closeCompletedDialog(page);
};

const closeCompletedDialog = async (page: Page) => {
  await expect(page.getByText("Process completed successfully")).toBeVisible();
  await page.getByRole("button", { name: "OK" }).click();
};
