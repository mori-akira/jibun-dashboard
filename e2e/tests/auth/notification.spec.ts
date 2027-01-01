import type { Page } from "@playwright/test";

import { test, expect } from "../_fixtures";
import {
  deletePushSubscription,
  E2E_PUSH_ENDPOINT,
} from "../helpers/cleanup";

const API_PATH = "/api/v1/notifications/subscriptions";

test.afterEach(({ baseURL }) => deletePushSubscription(baseURL!));

// A headless browser cannot subscribe to a push service, so the subscription of the browser is faked.
// The API is the real one. Receiving a notification is not tested.
test("test push notification setting", async ({ page }) => {
  test.slow();
  await page.addInitScript(fakePushManager, E2E_PUSH_ENDPOINT);

  // === turn on (PC) ===
  await page.goto("/profile/setting", { waitUntil: "domcontentloaded" });
  await page.getByText("General", { exact: true }).click();
  // the first visit waits until the service worker has cached the files of all pages
  await expect(pushSwitch(page)).toBeEnabled({ timeout: 60000 });
  await expect(pushSwitch(page)).not.toBeChecked();
  const [putRes] = await Promise.all([
    waitForApi(page, "PUT"),
    pushSwitch(page).click(),
  ]);
  expect(putRes.status()).toBe(200);
  const { subscriptionId } = await putRes.json();
  await expect(pushSwitch(page)).toBeChecked();

  // === the device is registered again when the app starts (mobile) ===
  const [syncRes] = await Promise.all([
    waitForApi(page, "PUT"),
    page.goto("/m/profile/setting", { waitUntil: "domcontentloaded" }),
  ]);
  expect(syncRes.status()).toBe(200);
  await expect(pushSwitch(page)).toBeChecked();

  // === turn off ===
  const [deleteRes] = await Promise.all([
    waitForApi(page, "DELETE"),
    pushSwitch(page).click(),
  ]);
  expect(deleteRes.status()).toBe(204);
  // the front and the API make the same ID from the endpoint
  expect(new URL(deleteRes.url()).pathname).toBe(
    `${API_PATH}/${subscriptionId}`
  );
  await expect(pushSwitch(page)).not.toBeChecked();
});

const pushSwitch = (page: Page) =>
  page.getByRole("switch", { name: "Push Notification" });

const waitForApi = (page: Page, method: string) =>
  page.waitForResponse(
    (res) =>
      res.request().method() === method &&
      new URL(res.url()).pathname.startsWith(API_PATH)
  );

// runs in the browser. localStorage keeps the subscription while the page moves
const fakePushManager = (endpoint: string) => {
  const KEY = "e2e-push-subscription";
  const subscription = {
    endpoint,
    toJSON: () => ({
      endpoint,
      expirationTime: null,
      keys: { p256dh: "B".repeat(87), auth: "a".repeat(22) },
    }),
    unsubscribe: async () => {
      localStorage.removeItem(KEY);
      return true;
    },
  } as unknown as PushSubscription;

  Object.defineProperty(Notification, "permission", { get: () => "granted" });
  Notification.requestPermission = async () => "granted";
  PushManager.prototype.getSubscription = async () =>
    localStorage.getItem(KEY) ? subscription : null;
  PushManager.prototype.subscribe = async () => {
    localStorage.setItem(KEY, "on");
    return subscription;
  };
};
