import { test, expect } from "../_fixtures";

// Saves the setting without changing it, so tests running in parallel see the same setting.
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
});
