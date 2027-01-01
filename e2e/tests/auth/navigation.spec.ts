import { test, expect } from "../_fixtures";

import { openSubMenu, openMobileMenu, openMobileSubMenu } from "../helpers/ui";

test("test navigation", async ({ page }) => {
  const userName = process.env.E2E_USERNAME;
  if (!userName) {
    throw new Error("E2E_USERNAME is not set");
  }

  // top
  await page.goto("/", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");

  // salary
  await Promise.all([
    page.waitForURL("**/salary"),
    page.getByRole("link", { name: "Salary" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Salary", { exact: true })
  ).toBeVisible();

  // financial asset
  await Promise.all([
    page.waitForURL("**/financial-asset"),
    page.getByRole("link", { name: "Financial Asset" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Financial Asset", { exact: true })
  ).toBeVisible();

  // qualification
  await Promise.all([
    page.waitForURL("**/qualification"),
    page.getByRole("link", { name: "Qualification" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Qualification", { exact: true })
  ).toBeVisible();

  // vocabulary
  await Promise.all([
    page.waitForURL("**/vocabulary"),
    page.getByRole("link", { name: "Vocabulary" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Vocabulary", { exact: true })
  ).toBeVisible();

  // weight
  await Promise.all([
    page.waitForURL("**/weight"),
    page.getByRole("link", { name: "Weight" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Weight", { exact: true })
  ).toBeVisible();

  // home
  await Promise.all([
    page.waitForURL(""),
    page.getByRole("link", { name: "Home" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Home", { exact: true })
  ).toBeVisible();

  // edit profile
  await openSubMenu(page, userName);
  await Promise.all([
    page.waitForURL("**/profile/edit"),
    page.getByRole("link", { name: "Edit Profile" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Edit Profile", { exact: true })
  ).toBeVisible();

  // change password
  await openSubMenu(page, userName);
  await Promise.all([
    page.waitForURL("**/profile/change-password"),
    page.getByRole("link", { name: "Change Password" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Change Password", { exact: true })
  ).toBeVisible();

  // setting
  await openSubMenu(page, userName);
  await Promise.all([
    page.waitForURL("**/setting"),
    page.getByRole("link", { name: "Setting" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Setting", { exact: true })
  ).toBeVisible();

  // shared-links
  await openSubMenu(page, userName);
  await Promise.all([
    page.waitForURL("**/profile/shared-links"),
    page.getByRole("link", { name: "Shared Links" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Shared Links", { exact: true })
  ).toBeVisible();

  // top
  await Promise.all([
    page.waitForURL(""),
    page.getByTestId("app-header-title").click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Home", { exact: true })
  ).toBeVisible();

  // mobile top
  await page.goto("/m", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");

  // salary
  await openMobileMenu(page);
  await Promise.all([
    page.waitForURL("**/salary"),
    page.getByRole("link", { name: "Salary" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Salary", { exact: true })
  ).toBeVisible();

  // financial asset
  await openMobileMenu(page);
  await Promise.all([
    page.waitForURL("**/financial-asset"),
    page.getByRole("link", { name: "Financial Asset" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Financial Asset", { exact: true })
  ).toBeVisible();

  // qualification
  await openMobileMenu(page);
  await Promise.all([
    page.waitForURL("**/qualification"),
    page.getByRole("link", { name: "Qualification" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Qualification", { exact: true })
  ).toBeVisible();

  // vocabulary
  await openMobileMenu(page);
  await Promise.all([
    page.waitForURL("**/vocabulary"),
    page.getByRole("link", { name: "Vocabulary" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Vocabulary", { exact: true })
  ).toBeVisible();

  // weight
  await openMobileMenu(page);
  await Promise.all([
    page.waitForURL("**/weight"),
    page.getByRole("link", { name: "Weight" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Weight", { exact: true })
  ).toBeVisible();

  // setting
  await openMobileSubMenu(page);
  await Promise.all([
    page.waitForURL("**/m/profile/setting"),
    page.getByRole("link", { name: "Setting" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Setting", { exact: true })
  ).toBeVisible();

  // home
  await openMobileMenu(page);
  await Promise.all([
    page.waitForURL(""),
    page.getByRole("link", { name: "Home" }).click(),
  ]);
  await expect(
    page.getByRole("main").getByText("Home", { exact: true })
  ).toBeVisible();
});
