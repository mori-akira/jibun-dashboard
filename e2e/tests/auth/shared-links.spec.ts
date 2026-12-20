import { test, expect } from "../_fixtures";
import { openSubMenu } from "../helpers/ui";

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

  // open add modal
  await page.getByRole("button", { name: "Add New One" }).click();

  // select data type: Qualification only
  await page.getByRole("dialog").getByText("Qualification").click();

  // set expiry date (1 year from now)
  const currentDate = new Date().toLocaleDateString("sv-SE", { timeZone: "Asia/Tokyo" });
  page.locator('[data-test-id="dp-input"]').click();
  await page.locator(`[data-test-id="dp-${currentDate}"]`).click();
  await page.locator('[data-test-id="select-button"]').click();

  // execute
  await page.getByRole("button", { name: "Execute", exact: true }).click();
  await page.getByRole("button", { name: "OK", exact: true }).click();

  // verify link appears in table with its data type
  const linkRow = page.locator("table tbody tr").first();
  await expect(linkRow.getByText("qualification", { exact: true })).toBeVisible();
  await expect(linkRow.getByText("active", { exact: true })).toBeVisible();

  // verify Shared Links summary on PC home
  await page.goto("/", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");
  await expect(
    page.getByRole("main").getByText("Shared Links", { exact: true })
  ).toBeVisible();
  await expect(page.locator("span.bg-green-600").getByText("active")).toBeVisible();

  // verify Shared Links summary on mobile home
  await page.goto("/m", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");
  await expect(
    page.getByRole("main").getByText("Shared Links", { exact: true })
  ).toBeVisible();
  await expect(page.locator("span.bg-green-600").getByText("active")).toBeVisible();

  // back to shared-links page to get share URL
  await page.goto("/profile/shared-links", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");
  const shareUrlLink = page.locator("a[href*='/share/']").first();
  const shareUrl = await shareUrlLink.getAttribute("href");
  expect(shareUrl).toBeTruthy();

  // navigate to share URL (authenticated)
  await page.goto(shareUrl!, { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");

  // verify share URL is accessible without auth (new browser context)
  const unauthContext = await browser.newContext();
  const unauthPage = await unauthContext.newPage();
  const shareToken = new URL(shareUrl!, baseURL).pathname.split("/")[2];
  const waitForShareApi = (resource: string) =>
    unauthPage.waitForResponse((res) =>
      new URL(res.url()).pathname.endsWith(
        `/api/v1/share/${shareToken}/${resource}`
      )
    );
  const [qualificationsRes, salariesRes, vocabulariesRes] = await Promise.all([
    waitForShareApi("qualifications"),
    waitForShareApi("salaries"),
    waitForShareApi("vocabularies"),
    unauthPage.goto(shareUrl!, { waitUntil: "domcontentloaded" }),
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
  expect(vocabulariesRes.status()).toBe(403);
  await expect(
    unauthPage.getByText("This share link does not include salary data.")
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

  // back to shared-links page
  await page.goto("/profile/shared-links", { waitUntil: "domcontentloaded" });
  await page.waitForLoadState("networkidle");

  // delete the shared link
  await page.locator("table tbody tr").first().locator("span.iconify.i-tabler\\:trash").click();
  await page.getByRole("button", { name: "Yes", exact: true }).click();

  // verify link is removed
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("No Item")).toBeVisible();
});
