import { Configuration } from "~/generated/api/client/configuration";
import {
  CardbookApi,
  FileApi,
  FinancialAssetApi,
  NotificationApi,
  QualificationApi,
  SalaryApi,
  SettingApi,
  ShareApi,
  SharedLinkApi,
  UserApi,
  VocabularyApi,
  WeightApi,
} from "~/generated/api/client/api";
import { useAuth } from "~/composables/common/useAuth";

export const useApiClient = () => {
  const { getAccessToken } = useAuth();

  const getConfiguration = () => {
    return new Configuration({
      baseOptions: {
        headers: { Authorization: `Bearer ${getAccessToken() || ""}` },
      },
    });
  };

  const getPublicConfiguration = () => new Configuration();

  const getCardbookApi = () => new CardbookApi(getConfiguration());
  const getFileApi = () => new FileApi(getConfiguration());
  const getFinancialAssetApi = () =>
    new FinancialAssetApi(getConfiguration());
  const getNotificationApi = () => new NotificationApi(getConfiguration());
  const getQualificationApi = () => new QualificationApi(getConfiguration());
  const getSalaryApi = () => new SalaryApi(getConfiguration());
  const getSettingApi = () => new SettingApi(getConfiguration());
  const getShareApi = () => new ShareApi(getPublicConfiguration());
  const getSharedLinkApi = () => new SharedLinkApi(getConfiguration());
  const getUserApi = () => new UserApi(getConfiguration());
  const getVocabularyApi = () => new VocabularyApi(getConfiguration());
  const getWeightApi = () => new WeightApi(getConfiguration());

  return {
    getConfiguration,
    getCardbookApi,
    getFileApi,
    getFinancialAssetApi,
    getNotificationApi,
    getQualificationApi,
    getSalaryApi,
    getSettingApi,
    getShareApi,
    getSharedLinkApi,
    getUserApi,
    getVocabularyApi,
    getWeightApi,
  };
};
