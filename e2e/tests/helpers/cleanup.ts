import {
  CardbookApi,
  FinancialAssetApi,
  QualificationApi,
  SalaryApi,
  SharedLinkApi,
  UserApi,
  VocabularyApi,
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
  await Promise.all(salaries.map((s) => api.deleteSalariesById(s.salaryId!)));
}

export async function deleteFinancialAssets(baseURL: string) {
  const api = new FinancialAssetApi(createConfig(baseURL));
  const { data: snapshots } = await api.getFinancialAssetSnapshots();
  // one by one: which prices the API deletes depends on the snapshots that are left
  for (const { account, baseDate } of snapshots) {
    await api.deleteFinancialAssetSnapshots(account, baseDate);
  }
}

export async function deleteQualifications(baseURL: string) {
  const api = new QualificationApi(createConfig(baseURL));
  const { data: qualifications } = await api.getQualifications();
  await Promise.all(
    qualifications.map((q) => api.deleteQualificationsById(q.qualificationId!))
  );
}

export async function deleteVocabularies(baseURL: string) {
  const api = new VocabularyApi(createConfig(baseURL));
  const [{ data: vocabularies }, { data: tags }, { data: histories }] =
    await Promise.all([
      api.getVocabularies(),
      api.getVocabularyTags(),
      api.getVocabularyQuizHistories(),
    ]);
  await Promise.all([
    ...vocabularies.map((v) => api.deleteVocabulariesById(v.vocabularyId!)),
    ...tags.map((t) => api.deleteVocabularyTagsById(t.vocabularyTagId!)),
    ...histories.map((h) =>
      api.deleteVocabularyQuizHistoriesById(h.quizHistoryId!)
    ),
  ]);
}

export async function deleteCardbooks(baseURL: string) {
  const api = new CardbookApi(createConfig(baseURL));
  // the API deletes the cards and the quiz histories with the cardbook
  const { data: cardbooks } = await api.getCardbooks();
  await Promise.all(
    cardbooks.map((b) => api.deleteCardbooksById(b.cardbookId!))
  );
}

export async function deleteSharedLinks(baseURL: string) {
  const api = new SharedLinkApi(createConfig(baseURL));
  const { data: links } = await api.getSharedLinks();
  await Promise.all(links.map((l) => api.deleteSharedLinksById(l.token!)));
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
