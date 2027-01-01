import { test } from "@playwright/test";

import * as cleanup from "../helpers/cleanup";

test("seed data", async ({ baseURL }) => {
  await cleanup.resetUser(baseURL!);
  await cleanup.deleteSalaries(baseURL!);
  await cleanup.deleteFinancialAssets(baseURL!);
  await cleanup.deleteQualifications(baseURL!);
  await cleanup.deleteVocabularies(baseURL!);
  await cleanup.deleteCardbooks(baseURL!);
  await cleanup.deleteWeights(baseURL!);
  await cleanup.resetReminderTimes(baseURL!);
  await cleanup.deletePushSubscription(baseURL!);
  await cleanup.deleteSharedLinks(baseURL!);
});
