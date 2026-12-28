import { test } from "@playwright/test";

import * as cleanup from "../helpers/cleanup";

test("seed data", async ({ baseURL }) => {
  await Promise.all([
    cleanup.resetUser(baseURL!),
    cleanup.deleteSalaries(baseURL!),
    cleanup.deleteFinancialAssets(baseURL!),
    cleanup.deleteQualifications(baseURL!),
    cleanup.deleteVocabularies(baseURL!),
    cleanup.deleteCardbooks(baseURL!),
    cleanup.deleteSharedLinks(baseURL!),
  ]);
});
