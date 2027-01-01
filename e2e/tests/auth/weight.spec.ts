import type { Page } from "@playwright/test";

import { test, expect } from "../_fixtures";
import { deleteWeights } from "../helpers/cleanup";

const today = new Date().toLocaleDateString("sv-SE", {
  timeZone: "Asia/Tokyo",
});
// the previous month has no future date, whatever day the test runs on
const previousMonth = getPreviousMonth(today);
const [day1, day2, day3] = ["10", "11", "12"].map(
  (day) => `${previousMonth}-${day}`
) as [string, string, string];

const RED = /text-red-700/;
const BLUE = /text-blue-700/;
const BLACK = /text-black/;

test.afterEach(({ baseURL }) => deleteWeights(baseURL!));

test("test weight function", async ({ page }) => {
  test.slow();

  // === no records ===
  await page.goto("/weight", { waitUntil: "domcontentloaded" });
  await expect(page.getByText("No records in this period.")).toBeVisible();
  await expect(page.locator("canvas")).toHaveCount(0);
  await expect(page.getByText(today.slice(0, 7), { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Next month" })).toBeDisabled();

  // === record ===
  await page.getByRole("button", { name: "Previous month" }).click();
  await expect(page.getByText(previousMonth, { exact: true })).toBeVisible();

  // only up to one decimal place is accepted
  await openEditor(page, day1);
  await expect(dialogButton(page, "Delete")).toHaveCount(0);
  await weightInput(page).fill("66.05");
  await weightInput(page).blur();
  await expect(
    page.getByText("Please enter up to one decimal place.")
  ).toBeVisible();
  await expect(dialogButton(page, "Execute")).toBeDisabled();
  // the error disappears as soon as the value is corrected, without leaving the input
  await weightInput(page).fill("66");
  await expect(dialogButton(page, "Execute")).toBeEnabled();
  await submitWeight(page, "66");
  await checkWeight(page, day1, "66.0", BLACK);

  await openEditor(page, day2);
  await submitWeight(page, "66.5");
  await checkWeight(page, day2, "66.5", RED);

  await openEditor(page, day3);
  await submitWeight(page, "65.8");
  await checkWeight(page, day3, "65.8", BLUE);

  // === overwrite ===
  await openEditor(page, day2);
  await expect(weightInput(page)).toHaveValue("66.5");
  await submitWeight(page, "65.5");
  await checkWeight(page, day2, "65.5", BLUE);
  await checkWeight(page, day3, "65.8", RED);

  // === today ===
  await page.getByRole("button", { name: "Today", exact: true }).click();
  await openEditor(page, today);
  await submitWeight(page, "65.8");
  await checkWeight(page, today, "65.8", BLACK);

  // === graph ===
  for (const period of ["1M", "3M", "1Y", "All"]) {
    await page.getByText(period, { exact: true }).click();
    await expect(page.locator("canvas")).toBeVisible();
  }

  // === mobile ===
  await page.goto("/m/weight", { waitUntil: "domcontentloaded" });
  await checkWeight(page, today, "65.8", BLACK);
  await expect(page.getByText("3M", { exact: true })).toHaveCount(0);
  for (const period of ["All", "1M"]) {
    await page.getByText(period, { exact: true }).click();
    await expect(page.locator("canvas")).toBeVisible();
  }
  await openEditor(page, today);
  await submitWeight(page, "66.1");
  await checkWeight(page, today, "66.1", RED);

  // === delete ===
  await page.goto("/weight", { waitUntil: "domcontentloaded" });
  await checkWeight(page, today, "66.1", RED);
  await deleteWeight(page, today);
  await page.getByRole("button", { name: "Previous month" }).click();
  for (const date of [day1, day2, day3]) {
    await deleteWeight(page, date);
  }
  await expect(page.getByText("No records in this period.")).toBeVisible();
});

function getPreviousMonth(date: string) {
  const d = new Date(`${date.slice(0, 7)}-01T00:00:00Z`);
  d.setUTCMonth(d.getUTCMonth() - 1);
  return d.toISOString().slice(0, 7);
}

// the label of a date is followed by its weight when it has a record
const dateButton = (page: Page, date: string) =>
  page.getByRole("button", { name: date });

const weightInput = (page: Page) => page.getByRole("spinbutton");

const dialogButton = (page: Page, name: string) =>
  page.getByRole("button", { name, exact: true });

const openEditor = async (page: Page, date: string) => {
  await dateButton(page, date).click();
  await expect(weightInput(page)).toBeVisible();
};

const submitWeight = async (page: Page, weight: string) => {
  await weightInput(page).fill(weight);
  await dialogButton(page, "Execute").click();
  await expect(weightInput(page)).toHaveCount(0);
};

const checkWeight = async (
  page: Page,
  date: string,
  weight: string,
  color: RegExp
) => {
  await expect(
    page.getByRole("button", { name: `${date} ${weight} kg`, exact: true })
  ).toBeVisible();
  await expect(
    dateButton(page, date).getByText(weight, { exact: true })
  ).toHaveClass(color);
};

const deleteWeight = async (page: Page, date: string) => {
  await openEditor(page, date);
  await dialogButton(page, "Delete").click();
  await expect(
    page.getByText("Confirm deletion of this record?")
  ).toBeVisible();
  await page.getByRole("button", { name: "Yes" }).click();
  await expect(
    page.getByRole("button", { name: date, exact: true })
  ).toBeVisible();
};
