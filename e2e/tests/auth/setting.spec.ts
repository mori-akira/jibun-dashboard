import type { Page } from "@playwright/test";

import { test, expect } from "../_fixtures";
import { resetReminderTimes } from "../helpers/cleanup";

test.afterEach(({ baseURL }) => resetReminderTimes(baseURL!));

// Only changes the reminder times, which no other test reads, so tests running in parallel see the same setting.
test("test setting function", async ({ page }) => {
  // open the setting page and keep the setting it loads
  const [getRes] = await Promise.all([
    page.waitForResponse(
      (res) =>
        res.request().method() === "GET" &&
        new URL(res.url()).pathname.endsWith("/api/v1/settings")
    ),
    page.goto("/profile/setting", { waitUntil: "domcontentloaded" }),
  ]);
  // read the body right away: the browser drops it once the page moves on
  expect(getRes.status()).toBe(200);
  const loaded = await getRes.json();
  await page.waitForLoadState("networkidle");

  // the form shows the loaded setting
  await expect(
    page.getByRole("main").getByText("Setting", { exact: true })
  ).toBeVisible();

  // execute without changes
  const [putRes] = await Promise.all([
    page.waitForResponse(
      (res) =>
        res.request().method() === "PUT" &&
        new URL(res.url()).pathname.endsWith("/api/v1/settings")
    ),
    page.getByRole("button", { name: "Execute", exact: true }).click(),
  ]);
  expect(putRes.ok()).toBe(true);
  const saved = putRes.request().postDataJSON();
  expect(saved.salary).toEqual(loaded.salary);
  expect(saved.financialAsset).toEqual(loaded.financialAsset);
  expect(saved.qualification).toEqual(loaded.qualification);

  await expect(page.getByText("Process completed successfully")).toBeVisible();
  // the top page also gets the setting: wait for that response, or it would be taken for the reload below
  // and its body dropped when the page moves on. "networkidle" does not wait here, as the page is not reloaded
  await Promise.all([
    page.waitForResponse(
      (res) =>
        res.request().method() === "GET" &&
        new URL(res.url()).pathname.endsWith("/api/v1/settings")
    ),
    page.getByRole("button", { name: "OK", exact: true }).click(),
  ]);
  await page.waitForURL((url) => url.pathname === "/");

  // the saved setting is returned as it was
  const [reloadRes] = await Promise.all([
    page.waitForResponse(
      (res) =>
        res.request().method() === "GET" &&
        new URL(res.url()).pathname.endsWith("/api/v1/settings")
    ),
    page.goto("/profile/setting", { waitUntil: "domcontentloaded" }),
  ]);
  const reloaded = await reloadRes.json();
  expect(reloaded.salary).toEqual(loaded.salary);
  expect(reloaded.financialAsset).toEqual(loaded.financialAsset);
  expect(reloaded.qualification).toEqual(loaded.qualification);
  await page.waitForLoadState("networkidle");

  // === reminder times (PC) ===
  await page.getByRole("main").getByText("Weight", { exact: true }).click();
  await expect(reminderTime(page, 1)).toHaveCount(0);
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(reminderTime(page, 1)).toHaveValue("07:00");
  await reminderTime(page, 1).fill("23:01");
  await page.getByRole("button", { name: "Add", exact: true }).click();

  // duplicates are not accepted
  await reminderTime(page, 2).fill("23:01");
  await expect(
    page.getByText("Reminder times must not be duplicated.")
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Execute", exact: true })
  ).toBeDisabled();
  await reminderTime(page, 2).fill("06:59");
  await execute(page);
  await page.waitForURL((url) => url.pathname === "/");

  // === reminder times (mobile) ===
  await page.goto("/m/profile/setting", { waitUntil: "domcontentloaded" });
  // the saved times are in order
  await expect(reminderTime(page, 1)).toHaveValue("06:59");
  await expect(reminderTime(page, 2)).toHaveValue("23:01");
  await page.getByRole("button", { name: "Delete Reminder Time 1" }).click();
  await expect(reminderTime(page, 2)).toHaveCount(0);

  // leaving with unsaved changes asks for confirmation
  await page.getByTestId("app-header-title").click();
  await expect(page.getByText("You have unsaved changes.")).toBeVisible();
  await page.getByRole("button", { name: "No", exact: true }).click();

  // the settings that the mobile page does not show are kept
  const mobileSaved = await execute(page);
  expect(mobileSaved.weight).toEqual({ reminderTimes: ["23:01"] });
  expect(mobileSaved.salary).toEqual(loaded.salary);
  expect(mobileSaved.financialAsset).toEqual(loaded.financialAsset);
  expect(mobileSaved.qualification).toEqual(loaded.qualification);
  await page.waitForURL((url) => url.pathname === "/m");
});

const reminderTime = (page: Page, index: number) =>
  page.getByLabel(`Reminder Time ${index}`, { exact: true });

/** Saves the setting, closes the dialog and returns the request body. */
const execute = async (page: Page) => {
  const [res] = await Promise.all([
    page.waitForResponse(
      (r) =>
        r.request().method() === "PUT" &&
        new URL(r.url()).pathname.endsWith("/api/v1/settings")
    ),
    page.getByRole("button", { name: "Execute", exact: true }).click(),
  ]);
  expect(res.ok()).toBe(true);
  await page.getByRole("button", { name: "OK", exact: true }).click();
  return res.request().postDataJSON();
};
