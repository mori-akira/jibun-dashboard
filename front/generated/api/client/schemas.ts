/* eslint-disable */
import { z } from "zod";

const I18n = z
  .object({
    localeCode: z.string().regex(/^[a-z]{2}$/),
    messages: z.record(z.string(), z.string()),
  })
  .partial()
  .passthrough();
const ErrorInfo = z
  .object({
    errors: z.array(
      z
        .object({
          errorCode: z.enum([
            "VALIDATION_ERROR",
            "MISSING_PARAMETER",
            "TYPE_MISMATCH",
            "INVALID_REQUEST_BODY",
            "INVALID_ARGUMENT",
            "UNEXPECTED_ERROR",
          ]),
          errorLevel: z.enum(["DEBUG", "INFO", "WARN", "ERROR", "CRITICAL"]),
          errorMessage: z.string(),
          errorItem: z.array(z.string()).optional(),
        })
        .passthrough(),
    ),
  })
  .partial()
  .passthrough();
const UserId = z.object({ userId: z.string() }).partial().passthrough();
const UserBase = z
  .object({
    userName: z.string().min(1).max(64),
    emailAddress: z.string().min(1).max(256).email(),
  })
  .passthrough();
const User = UserId.and(UserBase);
const Password = z
  .object({
    oldPassword: z
      .string()
      .min(8)
      .max(32)
      .regex(/^[a-zA-Z0-9!\"#\$%&'\(\)=~\|@{}\[\]\+\*,\.\/\\<>?_]+$/),
    newPassword: z
      .string()
      .min(8)
      .max(32)
      .regex(/^[a-zA-Z0-9!\"#\$%&'\(\)=~\|@{}\[\]\+\*,\.\/\\<>?_]+$/),
  })
  .passthrough();
const Setting = z
  .object({
    userId: z.string().optional(),
    salary: z
      .object({
        financialYearStartMonth: z.number().int().gte(1).lte(12),
        transitionItemCount: z.number().int().gte(1).lte(10),
        compareDataColors: z
          .array(
            z.string().regex(/#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})/),
          )
          .min(3)
          .max(3),
      })
      .passthrough(),
    financialAsset: z
      .object({
        stockColor: z
          .string()
          .regex(/#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})/),
        etfColor: z
          .string()
          .regex(/#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})/),
        fundColor: z
          .string()
          .regex(/#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})/),
      })
      .passthrough(),
    qualification: z
      .object({
        rankAColor: z
          .string()
          .regex(/#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})/),
        rankBColor: z
          .string()
          .regex(/#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})/),
        rankCColor: z
          .string()
          .regex(/#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})/),
        rankDColor: z
          .string()
          .regex(/#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})/),
      })
      .passthrough(),
    weight: z
      .object({
        reminderTimes: z
          .array(z.string().regex(/^([01][0-9]|2[0-3]):[0-5][0-9]$/))
          .max(5),
      })
      .passthrough()
      .optional(),
  })
  .passthrough();
const postUploadUrl_Body = z
  .object({
    fileId: z.string().uuid(),
    expiresIn: z.number().int().gte(1).lte(604800),
  })
  .partial()
  .passthrough();
const UploadUrl = z
  .object({
    fileId: z.string().uuid(),
    uploadUrl: z.string().url(),
    expireDateTime: z.string().datetime({ offset: true }).optional(),
  })
  .passthrough();
const DownloadUrl = z
  .object({
    downloadUrl: z.string().url(),
    expireDateTime: z.string().datetime({ offset: true }).optional(),
  })
  .passthrough();
const SalaryId = z
  .object({ salaryId: z.string().uuid() })
  .partial()
  .passthrough();
const SalaryBase = z
  .object({
    targetDate: z.string(),
    overview: z
      .object({
        grossIncome: z.number().int().gte(0),
        netIncome: z.number().int().gte(0),
        operatingTime: z.number().gte(0),
        overtime: z.number().gte(0),
        bonus: z.number().int().gte(0),
        bonusTakeHome: z.number().int().gte(0),
      })
      .passthrough(),
    structure: z
      .object({
        basicSalary: z.number().int().gte(0),
        overtimePay: z.number().int().gte(0),
        housingAllowance: z.number().int().gte(0),
        positionAllowance: z.number().int().gte(0),
        other: z.number().int().gte(0),
      })
      .passthrough(),
    payslipData: z.array(
      z
        .object({
          key: z.string(),
          data: z.array(
            z.object({ key: z.string(), data: z.number() }).passthrough(),
          ),
        })
        .passthrough(),
    ),
  })
  .passthrough();
const Salary = SalaryId.and(SalaryBase);
const SalaryOcrTaskId = z
  .object({ ocrTaskId: z.string().uuid() })
  .partial()
  .passthrough();
const SalaryOcrTaskBase = z
  .object({
    status: z.enum(["PENDING", "RUNNING", "COMPLETED", "FAILED"]),
    targetDate: z.string(),
    createdAt: z.string().datetime({ offset: true }),
    updatedAt: z.string().datetime({ offset: true }),
  })
  .passthrough();
const SalaryOcrTask = SalaryOcrTaskId.and(SalaryOcrTaskBase);
const postSalaryOcrTasks_Body = z
  .object({ targetDate: z.string(), fileId: z.string().uuid() })
  .passthrough();
const QualificationId = z
  .object({ qualificationId: z.string().uuid() })
  .partial()
  .passthrough();
const QualificationBase = z
  .object({
    order: z.number().int().gte(1),
    qualificationName: z.string().min(1).max(128),
    abbreviation: z.string().max(128).optional(),
    version: z.string().max(128).optional(),
    status: z.enum(["dream", "planning", "acquired", "expired"]),
    rank: z.enum(["D", "C", "B", "A"]),
    organization: z.string().min(1).max(128),
    acquiredDate: z.string().optional(),
    expirationDate: z.string().optional(),
    officialUrl: z.string().url(),
    certificationUrl: z.string().url().optional(),
    badgeUrl: z.string().url().optional(),
    certificationAssetId: z.string().uuid().optional(),
  })
  .passthrough();
const Qualification = QualificationId.and(QualificationBase);
const VocabularyId = z
  .object({ vocabularyId: z.string().uuid() })
  .partial()
  .passthrough();
const VocabularyBase = z
  .object({
    name: z.string().min(1).max(128),
    description: z.string().max(2048).optional(),
  })
  .passthrough();
const VocabularyTagId = z
  .object({ vocabularyTagId: z.string().uuid() })
  .partial()
  .passthrough();
const VocabularyTagBase = z
  .object({
    order: z.number().int().gte(1),
    vocabularyTag: z.string().min(1).max(64),
  })
  .passthrough();
const VocabularyTag = VocabularyTagId.and(VocabularyTagBase);
const Vocabulary = VocabularyId.and(VocabularyBase).and(
  z
    .object({
      tags: z.array(VocabularyTag).max(64),
      createdDateTime: z.string().datetime({ offset: true }),
      updatedDateTime: z.string().datetime({ offset: true }),
    })
    .partial()
    .passthrough(),
);
const postVocabularies_Body = VocabularyBase.and(
  z
    .object({ tagIds: z.array(z.string().uuid()).max(64) })
    .partial()
    .passthrough(),
);
const VocabularyQuizHistoryId = z
  .object({ quizHistoryId: z.string().uuid() })
  .partial()
  .passthrough();
const VocabularyQuizHistoryAnswer = z
  .object({
    vocabularyId: z.string().uuid(),
    result: z.enum(["CORRECT", "INCORRECT"]),
  })
  .passthrough();
const VocabularyQuizHistoryBase = z
  .object({
    tagIds: z.array(z.string().uuid()).optional(),
    questionCount: z.number().int().gte(1),
    direction: z.enum(["FRONT_TO_BACK", "BACK_TO_FRONT"]),
    answers: z.array(VocabularyQuizHistoryAnswer).min(1),
  })
  .passthrough();
const VocabularyQuizHistory = VocabularyQuizHistoryId.and(
  VocabularyQuizHistoryBase,
).and(
  z
    .object({
      answeredAt: z.string().datetime({ offset: true }),
      correctCount: z.number().int().gte(0),
      incorrectCount: z.number().int().gte(0),
    })
    .passthrough(),
);
const VocabularyCheckResultId = z
  .object({ vocabularyCheckResultId: z.string().uuid() })
  .partial()
  .passthrough();
const VocabularyCheckResultBase = z
  .object({
    vocabularyId: z.string().uuid(),
    vocabularyName: z.string(),
    severity: z.enum(["HIGH", "MEDIUM", "LOW"]),
    report: z.string(),
    vocabularyUpdatedAt: z.string().datetime({ offset: true }),
  })
  .passthrough();
const CheckResultStatusValue = z.enum(["UNCHECKED", "CHECKED"]);
const VocabularyCheckResultStatus = z
  .object({ status: CheckResultStatusValue })
  .passthrough();
const VocabularyCheckResult = VocabularyCheckResultId.and(
  VocabularyCheckResultBase,
)
  .and(VocabularyCheckResultStatus)
  .and(
    z
      .object({ checkedAt: z.string().datetime({ offset: true }) })
      .partial()
      .passthrough(),
  );
const CardbookId = z
  .object({ cardbookId: z.string().uuid() })
  .partial()
  .passthrough();
const CardbookBase = z
  .object({ name: z.string().min(1).max(128) })
  .passthrough();
const Cardbook = CardbookId.and(CardbookBase).and(
  z
    .object({
      createdDateTime: z.string().datetime({ offset: true }),
      updatedDateTime: z.string().datetime({ offset: true }),
    })
    .partial()
    .passthrough(),
);
const CardbookCardId = z
  .object({ cardId: z.string().uuid() })
  .partial()
  .passthrough();
const CardbookCardBase = z
  .object({
    front: z.string().min(1).max(512),
    back: z.string().max(2048).optional(),
  })
  .passthrough();
const CardbookCard = CardbookCardId.and(CardbookCardBase).and(
  z
    .object({
      cardbookId: z.string().uuid(),
      createdDateTime: z.string().datetime({ offset: true }),
      updatedDateTime: z.string().datetime({ offset: true }),
    })
    .partial()
    .passthrough(),
);
const CardbookQuizHistoryId = z
  .object({ quizHistoryId: z.string().uuid() })
  .partial()
  .passthrough();
const CardbookQuizHistoryAnswer = z
  .object({
    cardId: z.string().uuid(),
    result: z.enum(["CORRECT", "INCORRECT"]),
  })
  .passthrough();
const CardbookQuizHistoryBase = z
  .object({
    cardbookId: z.string().uuid(),
    questionCount: z.number().int().gte(1),
    direction: z.enum(["FRONT_TO_BACK", "BACK_TO_FRONT"]),
    answers: z.array(CardbookQuizHistoryAnswer).min(1),
  })
  .passthrough();
const CardbookQuizHistory = CardbookQuizHistoryId.and(
  CardbookQuizHistoryBase,
).and(
  z
    .object({
      answeredAt: z.string().datetime({ offset: true }),
      correctCount: z.number().int().gte(0),
      incorrectCount: z.number().int().gte(0),
    })
    .passthrough(),
);
const CardbookCheckResultId = z
  .object({ cardbookCheckResultId: z.string().uuid() })
  .partial()
  .passthrough();
const CardbookCheckResultBase = z
  .object({
    cardbookId: z.string().uuid(),
    cardId: z.string().uuid(),
    front: z.string(),
    severity: z.enum(["HIGH", "MEDIUM", "LOW"]),
    report: z.string(),
    cardUpdatedAt: z.string().datetime({ offset: true }),
  })
  .passthrough();
const CardbookCheckResultStatus = z
  .object({ status: CheckResultStatusValue })
  .passthrough();
const CardbookCheckResult = CardbookCheckResultId.and(CardbookCheckResultBase)
  .and(CardbookCheckResultStatus)
  .and(
    z
      .object({ checkedAt: z.string().datetime({ offset: true }) })
      .partial()
      .passthrough(),
  );
const FinancialAssetType = z.enum(["stock", "etf", "fund"]);
const FinancialAssetAccount = z.enum(["sbi", "nomura"]);
const FinancialAssetDepositType = z.enum([
  "specific",
  "nisa_growth",
  "nisa_tsumitate",
]);
const FinancialAssetPriceSource = z.enum(["csv", "mufg", "manual"]);
const FinancialAssetHolding = z
  .object({
    securityId: z.string().uuid(),
    code: z.string().min(1).max(16).optional(),
    name: z.string().min(1).max(256),
    assetType: FinancialAssetType,
    account: FinancialAssetAccount,
    baseDate: z.string(),
    depositType: FinancialAssetDepositType,
    quantity: z.number(),
    unitCost: z.number(),
    priceUnit: z.number().int().gte(1),
    price: z.number(),
    priceDate: z.string(),
    priceSource: FinancialAssetPriceSource,
    costAmount: z.number().int(),
    valuationAmount: z.number().int(),
    profitLoss: z.number().int(),
  })
  .passthrough();
const FinancialAssetHoldingDetail = z
  .object({
    account: FinancialAssetAccount,
    depositType: FinancialAssetDepositType,
    quantity: z.number().gt(0),
    unitCost: z.number().gte(0),
  })
  .passthrough();
const FinancialAssetHoldingBase = z
  .object({
    price: z.number().gte(0),
    details: z.array(FinancialAssetHoldingDetail).min(1).max(100),
  })
  .passthrough();
const FinancialAssetSecurityId = z
  .object({ securityId: z.string().uuid() })
  .partial()
  .passthrough();
const FinancialAssetTransitionBreakdown = z
  .object({
    assetType: FinancialAssetType,
    account: FinancialAssetAccount,
    depositType: FinancialAssetDepositType,
    costAmount: z.number().int(),
    valuationAmount: z.number().int(),
  })
  .passthrough();
const FinancialAssetTransition = z
  .object({
    targetMonth: z.string().regex(/^[0-9]{4}-(0[1-9]|1[0-2])$/),
    costAmount: z.number().int(),
    valuationAmount: z.number().int(),
    breakdowns: z.array(FinancialAssetTransitionBreakdown),
  })
  .passthrough();
const FinancialAssetSnapshotId = z
  .object({ account: FinancialAssetAccount, baseDate: z.string() })
  .passthrough();
const FinancialAssetSnapshot = FinancialAssetSnapshotId.and(
  z
    .object({
      holdingCount: z.number().int(),
      createdAt: z.string().datetime({ offset: true }),
      updatedAt: z.string().datetime({ offset: true }),
    })
    .passthrough(),
);
const FinancialAssetSnapshotHolding = z
  .object({
    code: z.string().min(1).max(16).optional(),
    name: z.string().min(1).max(256),
    assetType: FinancialAssetType,
    depositType: FinancialAssetDepositType,
    quantity: z.number().gt(0),
    unitCost: z.number().gte(0),
    price: z.number().gte(0),
    priceDate: z.string().optional(),
  })
  .passthrough();
const FinancialAssetSnapshotBase = z
  .object({ holdings: z.array(FinancialAssetSnapshotHolding).max(500) })
  .passthrough();
const FinancialAssetSecurityBase = z
  .object({ assetType: FinancialAssetType })
  .passthrough();
const FinancialAssetPriceTaskId = z
  .object({ taskId: z.string().uuid() })
  .partial()
  .passthrough();
const FinancialAssetPriceTaskStatus = z.enum([
  "PENDING",
  "RUNNING",
  "COMPLETED",
  "FAILED",
]);
const FinancialAssetPriceTaskBase = z
  .object({
    status: FinancialAssetPriceTaskStatus,
    createdAt: z.string().datetime({ offset: true }),
    updatedAt: z.string().datetime({ offset: true }),
  })
  .passthrough();
const FinancialAssetPriceTask = FinancialAssetPriceTaskId.and(
  FinancialAssetPriceTaskBase,
);
const WeightId = z.object({ targetDate: z.string() }).passthrough();
const WeightBase = z
  .object({ weight: z.number().gte(1).lte(500).multipleOf(0.1) })
  .passthrough();
const Weight = WeightId.and(WeightBase);
const WeightGoal = z
  .object({ weight: z.number().gte(1).lte(500).multipleOf(0.1) })
  .partial()
  .passthrough();
const WeightGoalBase = z
  .object({ weight: z.number().gte(1).lte(500).multipleOf(0.1) })
  .passthrough();
const PushSubscriptionBase = z
  .object({
    endpoint: z
      .string()
      .max(2048)
      .regex(/^https:\/\//)
      .url(),
    keys: z
      .object({
        p256dh: z.string().regex(/^[A-Za-z0-9_-]{87}$/),
        auth: z.string().regex(/^[A-Za-z0-9_-]{22}$/),
      })
      .passthrough(),
  })
  .passthrough();
const PushSubscriptionId = z
  .object({ subscriptionId: z.string().regex(/^[0-9a-f]{64}$/) })
  .passthrough();
const SharedLinkToken = z
  .object({ token: z.string().uuid() })
  .partial()
  .passthrough();
const SharedLinkBase = z
  .object({
    dataTypes: z
      .array(
        z.enum(["salary", "financialAsset", "qualification", "vocabulary"]),
      )
      .min(1),
    expiresAt: z.string(),
  })
  .passthrough();
const SharedLink = SharedLinkToken.and(SharedLinkBase).and(
  z.object({ shareUrl: z.string().url() }).partial().passthrough(),
);

export const schemas = {
  I18n,
  ErrorInfo,
  UserId,
  UserBase,
  User,
  Password,
  Setting,
  postUploadUrl_Body,
  UploadUrl,
  DownloadUrl,
  SalaryId,
  SalaryBase,
  Salary,
  SalaryOcrTaskId,
  SalaryOcrTaskBase,
  SalaryOcrTask,
  postSalaryOcrTasks_Body,
  QualificationId,
  QualificationBase,
  Qualification,
  VocabularyId,
  VocabularyBase,
  VocabularyTagId,
  VocabularyTagBase,
  VocabularyTag,
  Vocabulary,
  postVocabularies_Body,
  VocabularyQuizHistoryId,
  VocabularyQuizHistoryAnswer,
  VocabularyQuizHistoryBase,
  VocabularyQuizHistory,
  VocabularyCheckResultId,
  VocabularyCheckResultBase,
  CheckResultStatusValue,
  VocabularyCheckResultStatus,
  VocabularyCheckResult,
  CardbookId,
  CardbookBase,
  Cardbook,
  CardbookCardId,
  CardbookCardBase,
  CardbookCard,
  CardbookQuizHistoryId,
  CardbookQuizHistoryAnswer,
  CardbookQuizHistoryBase,
  CardbookQuizHistory,
  CardbookCheckResultId,
  CardbookCheckResultBase,
  CardbookCheckResultStatus,
  CardbookCheckResult,
  FinancialAssetType,
  FinancialAssetAccount,
  FinancialAssetDepositType,
  FinancialAssetPriceSource,
  FinancialAssetHolding,
  FinancialAssetHoldingDetail,
  FinancialAssetHoldingBase,
  FinancialAssetSecurityId,
  FinancialAssetTransitionBreakdown,
  FinancialAssetTransition,
  FinancialAssetSnapshotId,
  FinancialAssetSnapshot,
  FinancialAssetSnapshotHolding,
  FinancialAssetSnapshotBase,
  FinancialAssetSecurityBase,
  FinancialAssetPriceTaskId,
  FinancialAssetPriceTaskStatus,
  FinancialAssetPriceTaskBase,
  FinancialAssetPriceTask,
  WeightId,
  WeightBase,
  Weight,
  WeightGoal,
  WeightGoalBase,
  PushSubscriptionBase,
  PushSubscriptionId,
  SharedLinkToken,
  SharedLinkBase,
  SharedLink,
};
