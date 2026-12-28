import { FinancialAssetApi } from "../../generated/api/client/api";
import { Configuration } from "../../generated/api/client/configuration";

import { getTokenFromStorageState } from "./auth";

/**
 * Delete all imports of the test account, so that no holdings are left.
 */
export async function deleteFinancialAssets(baseURL: string) {
  const token = getTokenFromStorageState(baseURL);
  if (!token) {
    throw new Error("Access token did not find in storage state");
  }
  const api = new FinancialAssetApi(
    new Configuration({
      basePath: `${baseURL.replace(/\/$/, "")}/api/v1`,
      baseOptions: { headers: { Authorization: `Bearer ${token}` } },
    })
  );
  const { data: snapshots } = await api.getFinancialAssetSnapshots();
  for (const { account, baseDate } of snapshots) {
    await api.deleteFinancialAssetSnapshots(account, baseDate);
  }
}
