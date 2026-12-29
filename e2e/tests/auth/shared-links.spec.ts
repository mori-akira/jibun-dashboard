import type { Page } from "@playwright/test";

import { test, expect } from "../_fixtures";
import { deleteSharedLinks } from "../helpers/cleanup";
import { openSubMenu } from "../helpers/ui";

// Every test deletes all the links of the shared account, so run them one after another.
test.describe.configure({ mode: "default" });

test.afterEach(({ baseURL }) => deleteSharedLinks(baseURL!));

test("test shared-links function", async ({ page, browser, baseURL }) => {
  const userName = process.env.E2E_USERNAME;
  if (!userName) {
    throw new Error("E2E_USERNAME is not set");
  }

  // navigate to shared-links page
  await page.goto("/", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");
  await openSubMenu(page, userName);
  await Promise.all([
    page.waitForURL("**/profile/shared-links"),
    page.getByRole("link", { name: "Shared Links" }).click(),
  ]);

  // share Qualification only
  await createLink(page, "Qualification");

  // verify link appears in table with its data type
  const linkRow = page.locator("table tbody tr").first();
  await expect(linkRow.getByText("qualification", { exact: true })).toBeVisible();
  await expect(linkRow.getByText("active", { exact: true })).toBeVisible();

  const shareUrl = await getShareUrl(page);

  // navigate to share URL (authenticated)
  await page.goto(shareUrl, { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");

  // verify share URL is accessible without auth (new browser context)
  const unauthContext = await browser.newContext();
  const unauthPage = await unauthContext.newPage();
  const shareToken = new URL(shareUrl, baseURL).pathname.split("/")[2];
  const waitForShareApi = (resource: string) =>
    unauthPage.waitForResponse((res) =>
      new URL(res.url()).pathname.endsWith(
        `/api/v1/share/${shareToken}/${resource}`
      )
    );
  const [
    qualificationsRes,
    salariesRes,
    financialAssetsRes,
    vocabulariesRes,
  ] = await Promise.all([
    waitForShareApi("qualifications"),
    waitForShareApi("salaries"),
    waitForShareApi("financial-asset-transitions"),
    waitForShareApi("vocabularies"),
    unauthPage.goto(shareUrl, { waitUntil: "domcontentloaded" }),
  ]);
  await unauthPage.waitForLoadState("networkidle");

  const currentUrl = new URL(unauthPage.url());
  const cognitoDomain = process.env.E2E_COGNITO_DOMAIN ?? "";
  expect(currentUrl.host).not.toBe(cognitoDomain);
  expect(currentUrl.pathname).toMatch(/^\/share\//);

  // only the shared data type is readable; the others are forbidden
  expect(qualificationsRes.status()).toBe(200);
  expect(Array.isArray(await qualificationsRes.json())).toBe(true);
  expect(salariesRes.status()).toBe(403);
  expect(financialAssetsRes.status()).toBe(403);
  expect(vocabulariesRes.status()).toBe(403);
  await expect(
    unauthPage.getByText("This share link does not include salary data.")
  ).toBeVisible();
  await expect(
    unauthPage.getByText(
      "This share link does not include financial asset data."
    )
  ).toBeVisible();
  await expect(
    unauthPage.getByText("This share link does not include vocabulary data.")
  ).toBeVisible();
  await expect(
    unauthPage.getByText("This share link does not include qualification data.")
  ).toHaveCount(0);

  // the qualification page of the share link shows the result table
  // the new context does not inherit baseURL, so build an absolute URL
  await unauthPage.goto(
    new URL(`/share/${shareToken}/qualification`, baseURL).toString(),
    { waitUntil: "domcontentloaded" }
  );
  await unauthPage.waitForLoadState("networkidle");
  await expect(
    unauthPage.getByRole("main").getByText("Result", { exact: true })
  ).toBeVisible();
  await expect(
    unauthPage.getByText("This share link does not include qualification data.")
  ).toHaveCount(0);
  await unauthContext.close();

  await deleteLink(page);
});

test("test shared financial asset pages", async ({
  page,
  browser,
  baseURL,
}) => {
  await page.goto("/profile/shared-links", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");
  await createLink(page, "Financial Asset");
  await expect(
    page
      .locator("table tbody tr")
      .first()
      .getByText("financialAsset", { exact: true })
  ).toBeVisible();
  const shareUrl = new URL(await getShareUrl(page), baseURL);

  const unauthContext = await browser.newContext();
  const unauthPage = await unauthContext.newPage();
  const waitForShareApi = (resource: string) =>
    unauthPage.waitForResponse((res) =>
      new URL(res.url()).pathname.endsWith(
        `/api/v1${shareUrl.pathname}/${resource}`
      )
    );

  // dashboard. The financial asset test runs in parallel, so whether there are holdings is unknown
  const [transitionsRes] = await Promise.all([
    waitForShareApi("financial-asset-transitions"),
    unauthPage.goto(`${shareUrl}/financial-asset`, {
      waitUntil: "domcontentloaded",
    }),
  ]);
  expect(transitionsRes.status()).toBe(200);
  await expect(
    unauthPage
      .getByText("No holdings yet.")
      .or(unauthPage.getByText("Composition", { exact: true }))
  ).toBeVisible();

  // holdings
  const [holdingsRes] = await Promise.all([
    waitForShareApi("financial-asset-holdings"),
    unauthPage.getByRole("button", { name: "Holdings", exact: true }).click(),
  ]);
  expect(holdingsRes.status()).toBe(200);
  await expect(
    unauthPage.getByText("Valuation", { exact: true }).first()
  ).toBeVisible();

  // the shared pages are read-only
  for (const name of ["Edit", "Import", "Update Prices"]) {
    await expect(
      unauthPage.getByRole("button", { name, exact: true })
    ).toHaveCount(0);
  }
  await unauthContext.close();

  await deleteLink(page);
});

/** Creates a link that shares one data type and expires today. */
const createLink = async (page: Page, dataType: string) => {
  // open add modal
  await page.getByRole("button", { name: "Add New One" }).click();
  await page.getByRole("dialog").getByText(dataType).click();

  // set expiry date (today)
  const currentDate = new Date().toLocaleDateString("sv-SE", {
    timeZone: "Asia/Tokyo",
  });
  await page.locator('[data-test-id="dp-input"]').click();
  await page.locator(`[data-test-id="dp-${currentDate}"]`).click();
  await page.locator('[data-test-id="select-button"]').click();

  // execute
  await page.getByRole("button", { name: "Execute", exact: true }).click();
  await page.getByRole("button", { name: "OK", exact: true }).click();
};

const getShareUrl = async (page: Page) => {
  await page.goto("/profile/shared-links", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");
  const shareUrl = await page
    .locator("a[href*='/share/']")
    .first()
    .getAttribute("href");
  expect(shareUrl).toBeTruthy();
  return shareUrl!;
};

const deleteLink = async (page: Page) => {
  await page.goto("/profile/shared-links", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");
  await page
    .locator("table tbody tr")
    .first()
    .locator("span.iconify.i-tabler\\:trash")
    .click();
  await page.getByRole("button", { name: "Yes", exact: true }).click();

  // verify link is removed
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("No Item")).toBeVisible();
};
