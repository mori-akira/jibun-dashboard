import { createHash } from "crypto";

import {
  CardbookApi,
  FinancialAssetApi,
  NotificationApi,
  QualificationApi,
  SalaryApi,
  SettingApi,
  SharedLinkApi,
  UserApi,
  VocabularyApi,
  WeightApi,
} from "../../generated/api/client/api";
import { Configuration } from "../../generated/api/client/configuration";

import { getTokenFromStorageState } from "./auth";

// Bring the data of the test account back to the initial state, through the API.
// The seed runs all of them before the tests. A test that writes data runs the one of its feature in `afterEach`,
// so that a failure neither affects the other tests nor its own retry.

export async function resetUser(baseURL: string) {
  const userName = process.env.E2E_USERNAME;
  if (!userName) {
    throw new Error("E2E_USERNAME is not set");
  }
  const api = new UserApi(createConfig(baseURL));
  const { data: user } = await api.getUsers();
  if (user.userName !== userName || user.emailAddress !== userName) {
    await api.putUsers({ userName, emailAddress: userName });
  }
}

export async function deleteSalaries(baseURL: string) {
  const api = new SalaryApi(createConfig(baseURL));
  const { data: salaries } = await api.getSalaries();
  for (const { salaryId } of salaries) {
    await api.deleteSalariesById(salaryId!);
  }
}

export async function deleteFinancialAssets(baseURL: string) {
  const api = new FinancialAssetApi(createConfig(baseURL));
  const { data: snapshots } = await api.getFinancialAssetSnapshots();
  for (const { account, baseDate } of snapshots) {
    await api.deleteFinancialAssetSnapshots(account, baseDate);
  }
}

export async function deleteQualifications(baseURL: string) {
  const api = new QualificationApi(createConfig(baseURL));
  const { data: qualifications } = await api.getQualifications();
  for (const { qualificationId } of qualifications) {
    await api.deleteQualificationsById(qualificationId!);
  }
}

export async function deleteVocabularies(baseURL: string) {
  const api = new VocabularyApi(createConfig(baseURL));
  const { data: vocabularies } = await api.getVocabularies();
  for (const { vocabularyId } of vocabularies) {
    await api.deleteVocabulariesById(vocabularyId!);
  }
  const { data: tags } = await api.getVocabularyTags();
  for (const { vocabularyTagId } of tags) {
    await api.deleteVocabularyTagsById(vocabularyTagId!);
  }
  const { data: histories } = await api.getVocabularyQuizHistories();
  for (const { quizHistoryId } of histories) {
    await api.deleteVocabularyQuizHistoriesById(quizHistoryId!);
  }
}

export async function deleteCardbooks(baseURL: string) {
  const api = new CardbookApi(createConfig(baseURL));
  // the API deletes the cards and the quiz histories with the cardbook
  const { data: cardbooks } = await api.getCardbooks();
  for (const { cardbookId } of cardbooks) {
    await api.deleteCardbooksById(cardbookId!);
  }
}

export async function deleteWeights(baseURL: string) {
  const api = new WeightApi(createConfig(baseURL));
  const { data: weights } = await api.getWeights();
  for (const { targetDate } of weights) {
    await api.deleteWeights(targetDate);
  }
  await api.deleteWeightGoals();
}

export async function resetReminderTimes(baseURL: string) {
  const api = new SettingApi(createConfig(baseURL));
  const { data: setting } = await api.getSettings();
  if (setting.weight?.reminderTimes.length) {
    await api.putSettings({ ...setting, weight: { reminderTimes: [] } });
  }
}

// The API only accepts the hosts of push services. Nothing is registered there under this path
export const E2E_PUSH_ENDPOINT =
  "https://fcm.googleapis.com/fcm/send/jibun-dashboard-e2e";

export async function deletePushSubscription(baseURL: string) {
  const api = new NotificationApi(createConfig(baseURL));
  await api.deleteNotificationSubscriptions(
    createHash("sha256").update(E2E_PUSH_ENDPOINT).digest("hex")
  );
}

export async function deleteSharedLinks(baseURL: string) {
  const api = new SharedLinkApi(createConfig(baseURL));
  const { data: links } = await api.getSharedLinks();
  for (const { token } of links) {
    await api.deleteSharedLinksById(token!);
  }
}

function createConfig(baseURL: string) {
  const token = getTokenFromStorageState(baseURL);
  if (!token) {
    throw new Error("Access token did not find in storage state");
  }
  return new Configuration({
    basePath: `${baseURL.replace(/\/$/, "")}/api/v1`,
    baseOptions: {
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
      },
    },
  });
}
