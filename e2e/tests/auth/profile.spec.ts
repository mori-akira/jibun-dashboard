import { test, expect } from "../_fixtures";

import { resetUser } from "../helpers/cleanup";
import { openSubMenu } from "../helpers/ui";

test.afterEach(({ baseURL }) => resetUser(baseURL!));

test("test profile function", async ({ page }) => {
  const userName = process.env.E2E_USERNAME;
  if (!userName) {
    throw new Error("E2E_USERNAME is not set");
  }

  // access to top
  await page.goto("/", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");

  // access to edit profile
  await openSubMenu(page, userName);
  await Promise.all([
    page.waitForURL("**/profile/edit"),
    page.getByRole("link", { name: "Edit Profile" }).click(),
  ]);

  // input
  // keep the email: changing it makes Cognito send an email each time, and the emails per day are limited
  await page.getByRole("textbox", { name: "Name" }).fill("user-name");

  // execute
  await page.getByRole("button", { name: "Execute", exact: true }).click();
  await page.getByRole("button", { name: "OK", exact: true }).click();
  await page.waitForURL("");

  // check user name
  await expect(page.getByRole("banner").getByText("user-name")).toBeVisible();

  // check email
  await openSubMenu(page, "user-name");
  await expect(page.getByText(userName, { exact: true })).toBeVisible();

  // revert
  await Promise.all([
    page.waitForURL("**/profile/edit"),
    page.getByRole("link", { name: "Edit Profile" }).click(),
  ]);
  await page.getByRole("textbox", { name: "Name" }).fill(userName);
  await page.getByRole("button", { name: "Execute", exact: true }).click();
  await page.getByRole("button", { name: "OK", exact: true }).click();
  await page.waitForURL("");

  // check
  await expect(page.getByRole("banner").getByText(userName)).toBeVisible();
  await openSubMenu(page, userName);
  await expect(page.getByText(userName).nth(1)).toBeVisible();
});
