# Documentation for 自分ダッシュボードAPI定義

<a name="documentation-for-api-endpoints"></a>
## Documentation for API Endpoints

All URIs are relative to *http://localhost:4011*

| Class | Method | HTTP request | Description |
|------------ | ------------- | ------------- | -------------|
| *CardbookApi* | [**deleteCardbookCardsById**](Apis/CardbookApi.md#deleteCardbookCardsById) | **DELETE** /cardbooks/{cardbookId}/cards/{cardId} | カード削除(ID) |
*CardbookApi* | [**deleteCardbookQuizHistoriesById**](Apis/CardbookApi.md#deleteCardbookQuizHistoriesById) | **DELETE** /cardbook-quiz-histories/{quizHistoryId} | カード帳クイズ履歴削除(ID) |
*CardbookApi* | [**deleteCardbooksById**](Apis/CardbookApi.md#deleteCardbooksById) | **DELETE** /cardbooks/{cardbookId} | カード帳削除(ID) |
*CardbookApi* | [**getCardbookCards**](Apis/CardbookApi.md#getCardbookCards) | **GET** /cardbooks/{cardbookId}/cards | カード取得 |
*CardbookApi* | [**getCardbookCheckResults**](Apis/CardbookApi.md#getCardbookCheckResults) | **GET** /cardbook-check-results | カードチェック結果取得 |
*CardbookApi* | [**getCardbookQuizHistories**](Apis/CardbookApi.md#getCardbookQuizHistories) | **GET** /cardbook-quiz-histories | カード帳クイズ履歴取得 |
*CardbookApi* | [**getCardbooks**](Apis/CardbookApi.md#getCardbooks) | **GET** /cardbooks | カード帳取得 |
*CardbookApi* | [**getCardbooksById**](Apis/CardbookApi.md#getCardbooksById) | **GET** /cardbooks/{cardbookId} | カード帳取得(ID) |
*CardbookApi* | [**postCardbookCards**](Apis/CardbookApi.md#postCardbookCards) | **POST** /cardbooks/{cardbookId}/cards | カード登録 |
*CardbookApi* | [**postCardbookQuizHistories**](Apis/CardbookApi.md#postCardbookQuizHistories) | **POST** /cardbook-quiz-histories | カード帳クイズ履歴登録 |
*CardbookApi* | [**postCardbooks**](Apis/CardbookApi.md#postCardbooks) | **POST** /cardbooks | カード帳登録 |
*CardbookApi* | [**putCardbookCardsById**](Apis/CardbookApi.md#putCardbookCardsById) | **PUT** /cardbooks/{cardbookId}/cards/{cardId} | カード更新(ID) |
*CardbookApi* | [**putCardbookCheckResultStatusById**](Apis/CardbookApi.md#putCardbookCheckResultStatusById) | **PUT** /cardbook-check-results/{checkResultId}/status | カードチェック結果ステータス更新(ID) |
*CardbookApi* | [**putCardbooksById**](Apis/CardbookApi.md#putCardbooksById) | **PUT** /cardbooks/{cardbookId} | カード帳更新(ID) |
| *FileApi* | [**getUserAssetsDownloadUrl**](Apis/FileApi.md#getUserAssetsDownloadUrl) | **GET** /files/user-assets/download-url | ユーザーアセットダウンロードURL取得 |
*FileApi* | [**postUploadUrl**](Apis/FileApi.md#postUploadUrl) | **POST** /files/upload-url | アップロードURL取得 |
*FileApi* | [**uploadFilesMock**](Apis/FileApi.md#uploadFilesMock) | **PUT** /files/upload-mock | ローカル環境用Mock API |
| *FinancialAssetApi* | [**deleteFinancialAssetSnapshots**](Apis/FinancialAssetApi.md#deleteFinancialAssetSnapshots) | **DELETE** /financial-assets/snapshots/{account}/{baseDate} | 取込削除 |
*FinancialAssetApi* | [**getFinancialAssetHoldings**](Apis/FinancialAssetApi.md#getFinancialAssetHoldings) | **GET** /financial-assets/holdings | 保有銘柄取得 |
*FinancialAssetApi* | [**getFinancialAssetPriceTasksById**](Apis/FinancialAssetApi.md#getFinancialAssetPriceTasksById) | **GET** /financial-assets/price-tasks/{taskId} | 価格更新タスク取得(ID) |
*FinancialAssetApi* | [**getFinancialAssetSnapshots**](Apis/FinancialAssetApi.md#getFinancialAssetSnapshots) | **GET** /financial-assets/snapshots | 取込履歴取得 |
*FinancialAssetApi* | [**getFinancialAssetTransitions**](Apis/FinancialAssetApi.md#getFinancialAssetTransitions) | **GET** /financial-assets/transitions | 資産推移取得 |
*FinancialAssetApi* | [**postFinancialAssetPriceTasks**](Apis/FinancialAssetApi.md#postFinancialAssetPriceTasks) | **POST** /financial-assets/price-tasks | 価格更新タスク開始 |
*FinancialAssetApi* | [**putFinancialAssetHoldingsById**](Apis/FinancialAssetApi.md#putFinancialAssetHoldingsById) | **PUT** /financial-assets/holdings/{securityId} | 保有更新(銘柄ID) |
*FinancialAssetApi* | [**putFinancialAssetSecuritiesById**](Apis/FinancialAssetApi.md#putFinancialAssetSecuritiesById) | **PUT** /financial-assets/securities/{securityId} | 銘柄更新(ID) |
*FinancialAssetApi* | [**putFinancialAssetSnapshots**](Apis/FinancialAssetApi.md#putFinancialAssetSnapshots) | **PUT** /financial-assets/snapshots/{account}/{baseDate} | 取込登録 |
| *NotificationApi* | [**deleteNotificationSubscriptions**](Apis/NotificationApi.md#deleteNotificationSubscriptions) | **DELETE** /notifications/subscriptions/{subscriptionId} | プッシュ通知購読解除 |
*NotificationApi* | [**putNotificationSubscriptions**](Apis/NotificationApi.md#putNotificationSubscriptions) | **PUT** /notifications/subscriptions | プッシュ通知購読登録 |
| *QualificationApi* | [**deleteQualificationsById**](Apis/QualificationApi.md#deleteQualificationsById) | **DELETE** /qualifications/{qualificationId} | 資格情報削除(ID) |
*QualificationApi* | [**getQualifications**](Apis/QualificationApi.md#getQualifications) | **GET** /qualifications | 資格情報取得 |
*QualificationApi* | [**getQualificationsById**](Apis/QualificationApi.md#getQualificationsById) | **GET** /qualifications/{qualificationId} | 資格情報取得(ID) |
*QualificationApi* | [**postQualifications**](Apis/QualificationApi.md#postQualifications) | **POST** /qualifications | 資格情報登録 |
*QualificationApi* | [**putQualificationsById**](Apis/QualificationApi.md#putQualificationsById) | **PUT** /qualifications/{qualificationId} | 資格情報更新(ID) |
| *ResourceApi* | [**getResourcesI18n**](Apis/ResourceApi.md#getResourcesI18n) | **GET** /resources/i18n/{localeCode} | 国際化リソース取得 |
| *SalaryApi* | [**deleteSalariesById**](Apis/SalaryApi.md#deleteSalariesById) | **DELETE** /salaries/{salaryId} | 給与情報削除(ID) |
*SalaryApi* | [**getSalaries**](Apis/SalaryApi.md#getSalaries) | **GET** /salaries | 給与情報取得 |
*SalaryApi* | [**getSalariesById**](Apis/SalaryApi.md#getSalariesById) | **GET** /salaries/{salaryId} | 給与情報取得(ID) |
*SalaryApi* | [**getSalaryOcrTasks**](Apis/SalaryApi.md#getSalaryOcrTasks) | **GET** /salaries/ocr-tasks | 給与OCRタスク取得 |
*SalaryApi* | [**getSalaryOcrTasksById**](Apis/SalaryApi.md#getSalaryOcrTasksById) | **GET** /salaries/ocr-tasks/{ocrTaskId} | 給与OCRタスク取得(ID) |
*SalaryApi* | [**postSalaries**](Apis/SalaryApi.md#postSalaries) | **POST** /salaries | 給与情報登録 |
*SalaryApi* | [**postSalaryOcrTasks**](Apis/SalaryApi.md#postSalaryOcrTasks) | **POST** /salaries/ocr-tasks | 給与OCRタスク開始 |
*SalaryApi* | [**putSalariesById**](Apis/SalaryApi.md#putSalariesById) | **PUT** /salaries/{salaryId} | 給与情報更新(ID) |
| *SettingApi* | [**getSettings**](Apis/SettingApi.md#getSettings) | **GET** /settings | 設定情報取得 |
*SettingApi* | [**putSettings**](Apis/SettingApi.md#putSettings) | **PUT** /settings | 設定情報登録 |
| *ShareApi* | [**getShareFinancialAssetHoldings**](Apis/ShareApi.md#getShareFinancialAssetHoldings) | **GET** /share/{token}/financial-asset-holdings | 共有保有銘柄取得 |
*ShareApi* | [**getShareFinancialAssetTransitions**](Apis/ShareApi.md#getShareFinancialAssetTransitions) | **GET** /share/{token}/financial-asset-transitions | 共有資産推移取得 |
*ShareApi* | [**getShareInfo**](Apis/ShareApi.md#getShareInfo) | **GET** /share/{token} | 共有リンク情報取得 |
*ShareApi* | [**getShareQualifications**](Apis/ShareApi.md#getShareQualifications) | **GET** /share/{token}/qualifications | 共有資格情報取得 |
*ShareApi* | [**getShareSalaries**](Apis/ShareApi.md#getShareSalaries) | **GET** /share/{token}/salaries | 共有給与情報取得 |
*ShareApi* | [**getShareSetting**](Apis/ShareApi.md#getShareSetting) | **GET** /share/{token}/setting | 共有リンク発行者の設定情報取得 |
*ShareApi* | [**getShareVocabularies**](Apis/ShareApi.md#getShareVocabularies) | **GET** /share/{token}/vocabularies | 共有ボキャブラリー情報取得 |
*ShareApi* | [**getShareVocabularyTags**](Apis/ShareApi.md#getShareVocabularyTags) | **GET** /share/{token}/vocabulary-tags | 共有ボキャブラリータグ取得 |
| *SharedLinkApi* | [**deleteSharedLinksById**](Apis/SharedLinkApi.md#deleteSharedLinksById) | **DELETE** /shared-links/{token} | 共有リンク削除 |
*SharedLinkApi* | [**getSharedLinks**](Apis/SharedLinkApi.md#getSharedLinks) | **GET** /shared-links | 共有リンク一覧取得 |
*SharedLinkApi* | [**postSharedLinks**](Apis/SharedLinkApi.md#postSharedLinks) | **POST** /shared-links | 共有リンク作成 |
| *UserApi* | [**getUsers**](Apis/UserApi.md#getUsers) | **GET** /users | ユーザ情報取得 |
*UserApi* | [**putPassword**](Apis/UserApi.md#putPassword) | **PUT** /users/password | パスワード更新 |
*UserApi* | [**putUsers**](Apis/UserApi.md#putUsers) | **PUT** /users | ユーザ情報更新 |
| *VocabularyApi* | [**deleteVocabulariesById**](Apis/VocabularyApi.md#deleteVocabulariesById) | **DELETE** /vocabularies/{vocabularyId} | ボキャブラリー削除(ID) |
*VocabularyApi* | [**deleteVocabularyQuizHistoriesById**](Apis/VocabularyApi.md#deleteVocabularyQuizHistoriesById) | **DELETE** /vocabulary-quiz-histories/{quizHistoryId} | ボキャブラリークイズ履歴削除 (ID) |
*VocabularyApi* | [**deleteVocabularyTagsById**](Apis/VocabularyApi.md#deleteVocabularyTagsById) | **DELETE** /vocabulary-tags/{vocabularyTagId} | ボキャブラリータグ削除(ID) |
*VocabularyApi* | [**getVocabularies**](Apis/VocabularyApi.md#getVocabularies) | **GET** /vocabularies | ボキャブラリー取得 |
*VocabularyApi* | [**getVocabulariesById**](Apis/VocabularyApi.md#getVocabulariesById) | **GET** /vocabularies/{vocabularyId} | ボキャブラリー取得(ID) |
*VocabularyApi* | [**getVocabularyCheckResults**](Apis/VocabularyApi.md#getVocabularyCheckResults) | **GET** /vocabulary-check-results | ボキャブラリーチェック結果取得 |
*VocabularyApi* | [**getVocabularyQuizHistories**](Apis/VocabularyApi.md#getVocabularyQuizHistories) | **GET** /vocabulary-quiz-histories | ボキャブラリークイズ履歴取得 |
*VocabularyApi* | [**getVocabularyTags**](Apis/VocabularyApi.md#getVocabularyTags) | **GET** /vocabulary-tags | ボキャブラリータグ取得 |
*VocabularyApi* | [**getVocabularyTagsById**](Apis/VocabularyApi.md#getVocabularyTagsById) | **GET** /vocabulary-tags/{vocabularyTagId} | ボキャブラリータグ取得(ID) |
*VocabularyApi* | [**postVocabularies**](Apis/VocabularyApi.md#postVocabularies) | **POST** /vocabularies | ボキャブラリー登録 |
*VocabularyApi* | [**postVocabularyQuizHistories**](Apis/VocabularyApi.md#postVocabularyQuizHistories) | **POST** /vocabulary-quiz-histories | ボキャブラリークイズ履歴登録 |
*VocabularyApi* | [**postVocabularyTags**](Apis/VocabularyApi.md#postVocabularyTags) | **POST** /vocabulary-tags | ボキャブラリータグ登録 |
*VocabularyApi* | [**putVocabulariesById**](Apis/VocabularyApi.md#putVocabulariesById) | **PUT** /vocabularies/{vocabularyId} | ボキャブラリー更新(ID) |
*VocabularyApi* | [**putVocabularyCheckResultStatusById**](Apis/VocabularyApi.md#putVocabularyCheckResultStatusById) | **PUT** /vocabulary-check-results/{checkResultId}/status | ボキャブラリーチェック結果ステータス更新(ID) |
*VocabularyApi* | [**putVocabularyTagsById**](Apis/VocabularyApi.md#putVocabularyTagsById) | **PUT** /vocabulary-tags/{vocabularyTagId} | ボキャブラリータグ更新(ID) |
| *WeightApi* | [**deleteWeightGoals**](Apis/WeightApi.md#deleteWeightGoals) | **DELETE** /weight-goals | 目標体重削除 |
*WeightApi* | [**deleteWeights**](Apis/WeightApi.md#deleteWeights) | **DELETE** /weights/{targetDate} | 体重記録削除 |
*WeightApi* | [**getWeightGoals**](Apis/WeightApi.md#getWeightGoals) | **GET** /weight-goals | 目標体重取得 |
*WeightApi* | [**getWeights**](Apis/WeightApi.md#getWeights) | **GET** /weights | 体重記録取得 |
*WeightApi* | [**putWeightGoals**](Apis/WeightApi.md#putWeightGoals) | **PUT** /weight-goals | 目標体重登録 |
*WeightApi* | [**putWeights**](Apis/WeightApi.md#putWeights) | **PUT** /weights/{targetDate} | 体重記録登録 |


<a name="documentation-for-models"></a>
## Documentation for Models

 - [cardbook](./Models/cardbook.md)
 - [cardbookBase](./Models/cardbookBase.md)
 - [cardbookCard](./Models/cardbookCard.md)
 - [cardbookCardBase](./Models/cardbookCardBase.md)
 - [cardbookCardId](./Models/cardbookCardId.md)
 - [cardbookCheckResult](./Models/cardbookCheckResult.md)
 - [cardbookCheckResultBase](./Models/cardbookCheckResultBase.md)
 - [cardbookCheckResultId](./Models/cardbookCheckResultId.md)
 - [cardbookCheckResultStatus](./Models/cardbookCheckResultStatus.md)
 - [cardbookId](./Models/cardbookId.md)
 - [cardbookQuizHistory](./Models/cardbookQuizHistory.md)
 - [cardbookQuizHistoryAnswer](./Models/cardbookQuizHistoryAnswer.md)
 - [cardbookQuizHistoryBase](./Models/cardbookQuizHistoryBase.md)
 - [cardbookQuizHistoryId](./Models/cardbookQuizHistoryId.md)
 - [checkResultStatusValue](./Models/checkResultStatusValue.md)
 - [downloadUrl](./Models/downloadUrl.md)
 - [errorDetail](./Models/errorDetail.md)
 - [errorInfo](./Models/errorInfo.md)
 - [financialAssetAccount](./Models/financialAssetAccount.md)
 - [financialAssetDepositType](./Models/financialAssetDepositType.md)
 - [financialAssetHolding](./Models/financialAssetHolding.md)
 - [financialAssetHoldingBase](./Models/financialAssetHoldingBase.md)
 - [financialAssetHoldingDetail](./Models/financialAssetHoldingDetail.md)
 - [financialAssetPriceSource](./Models/financialAssetPriceSource.md)
 - [financialAssetPriceTask](./Models/financialAssetPriceTask.md)
 - [financialAssetPriceTaskBase](./Models/financialAssetPriceTaskBase.md)
 - [financialAssetPriceTaskId](./Models/financialAssetPriceTaskId.md)
 - [financialAssetPriceTaskStatus](./Models/financialAssetPriceTaskStatus.md)
 - [financialAssetSecurityBase](./Models/financialAssetSecurityBase.md)
 - [financialAssetSecurityId](./Models/financialAssetSecurityId.md)
 - [financialAssetSnapshot](./Models/financialAssetSnapshot.md)
 - [financialAssetSnapshotBase](./Models/financialAssetSnapshotBase.md)
 - [financialAssetSnapshotHolding](./Models/financialAssetSnapshotHolding.md)
 - [financialAssetSnapshotId](./Models/financialAssetSnapshotId.md)
 - [financialAssetTransition](./Models/financialAssetTransition.md)
 - [financialAssetTransitionBreakdown](./Models/financialAssetTransitionBreakdown.md)
 - [financialAssetType](./Models/financialAssetType.md)
 - [i18n](./Models/i18n.md)
 - [overview](./Models/overview.md)
 - [password](./Models/password.md)
 - [payslipData](./Models/payslipData.md)
 - [payslipData_data_inner](./Models/payslipData_data_inner.md)
 - [postSalaryOcrTasks_request](./Models/postSalaryOcrTasks_request.md)
 - [postUploadUrl_request](./Models/postUploadUrl_request.md)
 - [postVocabularies_request](./Models/postVocabularies_request.md)
 - [pushSubscriptionBase](./Models/pushSubscriptionBase.md)
 - [pushSubscriptionBase_keys](./Models/pushSubscriptionBase_keys.md)
 - [pushSubscriptionId](./Models/pushSubscriptionId.md)
 - [qualification](./Models/qualification.md)
 - [qualificationBase](./Models/qualificationBase.md)
 - [qualificationId](./Models/qualificationId.md)
 - [salary](./Models/salary.md)
 - [salaryBase](./Models/salaryBase.md)
 - [salaryId](./Models/salaryId.md)
 - [salaryOcrTask](./Models/salaryOcrTask.md)
 - [salaryOcrTaskBase](./Models/salaryOcrTaskBase.md)
 - [salaryOcrTaskId](./Models/salaryOcrTaskId.md)
 - [setting](./Models/setting.md)
 - [setting_financialAsset](./Models/setting_financialAsset.md)
 - [setting_qualification](./Models/setting_qualification.md)
 - [setting_salary](./Models/setting_salary.md)
 - [setting_weight](./Models/setting_weight.md)
 - [sharedLink](./Models/sharedLink.md)
 - [sharedLinkBase](./Models/sharedLinkBase.md)
 - [sharedLinkToken](./Models/sharedLinkToken.md)
 - [structure](./Models/structure.md)
 - [uploadUrl](./Models/uploadUrl.md)
 - [user](./Models/user.md)
 - [userBase](./Models/userBase.md)
 - [userId](./Models/userId.md)
 - [vocabulary](./Models/vocabulary.md)
 - [vocabularyBase](./Models/vocabularyBase.md)
 - [vocabularyCheckResult](./Models/vocabularyCheckResult.md)
 - [vocabularyCheckResultBase](./Models/vocabularyCheckResultBase.md)
 - [vocabularyCheckResultId](./Models/vocabularyCheckResultId.md)
 - [vocabularyCheckResultStatus](./Models/vocabularyCheckResultStatus.md)
 - [vocabularyId](./Models/vocabularyId.md)
 - [vocabularyQuizHistory](./Models/vocabularyQuizHistory.md)
 - [vocabularyQuizHistoryAnswer](./Models/vocabularyQuizHistoryAnswer.md)
 - [vocabularyQuizHistoryBase](./Models/vocabularyQuizHistoryBase.md)
 - [vocabularyQuizHistoryId](./Models/vocabularyQuizHistoryId.md)
 - [vocabularyTag](./Models/vocabularyTag.md)
 - [vocabularyTagBase](./Models/vocabularyTagBase.md)
 - [vocabularyTagId](./Models/vocabularyTagId.md)
 - [weight](./Models/weight.md)
 - [weightBase](./Models/weightBase.md)
 - [weightGoal](./Models/weightGoal.md)
 - [weightGoalBase](./Models/weightGoalBase.md)
 - [weightId](./Models/weightId.md)


<a name="documentation-for-authorization"></a>
## Documentation for Authorization

<a name="CognitoJwtAuth"></a>
### CognitoJwtAuth

- **Type**: HTTP Bearer Token authentication (JWT)

