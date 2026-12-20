package share

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// Conversions from DynamoDB items to API models.
// An item that breaks an invariant (an ID that is not a UUID, a malformed date) is reported as an error,
// which becomes a 500 response, as in back/.

func toSharedLinkBase(item *repository.SharedLinkItem) openapi.SharedLinkBase {
	types := make([]openapi.SharedLinkBaseDataTypes, 0, len(item.DataTypes))
	for _, t := range item.DataTypes {
		types = append(types, openapi.SharedLinkBaseDataTypes(t))
	}
	// validateToken has already parsed expiresAt, so the error cannot happen here.
	expiresAt, _ := time.Parse(dateLayout, item.ExpiresAt)
	return openapi.SharedLinkBase{DataTypes: types, ExpiresAt: openapi_types.Date{Time: expiresAt}}
}

// defaultSetting is used for a user without a setting, and for each missing attribute.
// Keep it in sync with back/src/main/resources/defaults/setting.yaml.
//
// TODO: move it to a shared package when the Setting resource is migrated.
var defaultSetting = repository.SettingItem{
	Salary: &repository.SalarySetting{
		FinancialYearStartMonth: ptr(4),
		TransitionItemCount:     ptr(5),
		CompareDataColors:       []string{"#EEBB44", "#EE88EE", "#44DDDD"},
	},
	Qualification: &repository.QualificationSetting{
		RankAColor: ptr("#2B7FFF"),
		RankBColor: ptr("#18CB56"),
		RankCColor: ptr("#FF6900"),
		RankDColor: ptr("#F0B100"),
	},
}

// toSetting fills in the defaults. Unlike back/, it does not save the default setting,
// so the public Share API stays read-only. The response is the same either way.
func toSetting(item *repository.SettingItem) openapi.Setting {
	d := defaultSetting
	salary := repository.SalarySetting{}
	qualification := repository.QualificationSetting{}
	if item != nil && item.Salary != nil {
		salary = *item.Salary
	}
	if item != nil && item.Qualification != nil {
		qualification = *item.Qualification
	}

	var s openapi.Setting
	s.Salary.FinancialYearStartMonth = *or(salary.FinancialYearStartMonth, d.Salary.FinancialYearStartMonth)
	s.Salary.TransitionItemCount = *or(salary.TransitionItemCount, d.Salary.TransitionItemCount)
	s.Salary.CompareDataColors = d.Salary.CompareDataColors
	if salary.CompareDataColors != nil {
		s.Salary.CompareDataColors = salary.CompareDataColors
	}
	s.Qualification.RankAColor = *or(qualification.RankAColor, d.Qualification.RankAColor)
	s.Qualification.RankBColor = *or(qualification.RankBColor, d.Qualification.RankBColor)
	s.Qualification.RankCColor = *or(qualification.RankCColor, d.Qualification.RankCColor)
	s.Qualification.RankDColor = *or(qualification.RankDColor, d.Qualification.RankDColor)
	return s
}

// payslipEntry has the same definition as the anonymous struct of openapi.PayslipData.Data,
// so the two types are identical and assignable.
type payslipEntry = struct {
	Data float64 `json:"data"`
	Key  string  `json:"key"`
}

func toSalary(item repository.SalaryItem) (openapi.Salary, error) {
	id, err := parseUUID(item.SalaryID)
	if err != nil {
		return openapi.Salary{}, fmt.Errorf("salaryId: %w", err)
	}
	targetDate, err := parseDate(item.TargetDate)
	if err != nil {
		return openapi.Salary{}, fmt.Errorf("targetDate of salary %s: %w", item.SalaryID, err)
	}
	payslip := make([]openapi.PayslipData, 0, len(item.PayslipData))
	for _, c := range item.PayslipData {
		entries := make([]payslipEntry, 0, len(c.Data))
		for _, e := range c.Data {
			entries = append(entries, payslipEntry{Key: e.Key, Data: e.Data})
		}
		payslip = append(payslip, openapi.PayslipData{Key: c.Key, Data: entries})
	}
	o, st := item.Overview, item.Structure
	return openapi.Salary{
		SalaryId:   &id,
		TargetDate: targetDate,
		Overview: openapi.Overview{
			GrossIncome:   o.GrossIncome,
			NetIncome:     o.NetIncome,
			OperatingTime: o.OperatingTime,
			Overtime:      o.Overtime,
			Bonus:         o.Bonus,
			BonusTakeHome: o.BonusTakeHome,
		},
		Structure: openapi.Structure{
			BasicSalary:       st.BasicSalary,
			OvertimePay:       st.OvertimePay,
			HousingAllowance:  st.HousingAllowance,
			PositionAllowance: st.PositionAllowance,
			Other:             st.Other,
		},
		PayslipData: payslip,
	}, nil
}

func toQualification(item repository.QualificationItem) (openapi.Qualification, error) {
	id, err := parseUUID(item.QualificationID)
	if err != nil {
		return openapi.Qualification{}, fmt.Errorf("qualificationId: %w", err)
	}
	acquired, err := parseOptionalDate(item.AcquiredDate)
	if err != nil {
		return openapi.Qualification{}, fmt.Errorf("acquiredDate of qualification %s: %w", item.QualificationID, err)
	}
	expiration, err := parseOptionalDate(item.ExpirationDate)
	if err != nil {
		return openapi.Qualification{}, fmt.Errorf("expirationDate of qualification %s: %w", item.QualificationID, err)
	}
	assetID, err := parseOptionalUUID(item.CertificationAssetID)
	if err != nil {
		return openapi.Qualification{}, fmt.Errorf("certificationAssetId of qualification %s: %w", item.QualificationID, err)
	}
	return openapi.Qualification{
		QualificationId:      &id,
		Order:                item.Order,
		QualificationName:    item.QualificationName,
		Abbreviation:         item.Abbreviation,
		Version:              item.Version,
		Status:               openapi.QualificationStatus(item.Status),
		Rank:                 openapi.QualificationRank(item.Rank),
		Organization:         item.Organization,
		AcquiredDate:         acquired,
		ExpirationDate:       expiration,
		OfficialUrl:          item.OfficialURL,
		CertificationUrl:     item.CertificationURL,
		BadgeUrl:             item.BadgeURL,
		CertificationAssetId: assetID,
	}, nil
}

func toVocabulary(item repository.VocabularyItem, tagByID map[string]repository.VocabularyTagItem) (openapi.Vocabulary, error) {
	id, err := parseUUID(item.VocabularyID)
	if err != nil {
		return openapi.Vocabulary{}, fmt.Errorf("vocabularyId: %w", err)
	}
	created, err := parseDateTime(item.CreatedDateTime)
	if err != nil {
		return openapi.Vocabulary{}, fmt.Errorf("createdDateTime of vocabulary %s: %w", item.VocabularyID, err)
	}
	updated, err := parseDateTime(item.UpdatedDateTime)
	if err != nil {
		return openapi.Vocabulary{}, fmt.Errorf("updatedDateTime of vocabulary %s: %w", item.VocabularyID, err)
	}
	// Tags keep the order of tagIds. IDs of deleted tags are skipped.
	tags := make([]openapi.VocabularyTag, 0, len(item.TagIDs))
	for _, tagID := range item.TagIDs {
		t, ok := tagByID[tagID]
		if !ok {
			continue
		}
		tag, err := toVocabularyTag(t)
		if err != nil {
			return openapi.Vocabulary{}, err
		}
		tags = append(tags, tag)
	}
	return openapi.Vocabulary{
		VocabularyId:    &id,
		Name:            item.Name,
		Description:     item.Description,
		Tags:            &tags,
		CreatedDateTime: &created,
		UpdatedDateTime: &updated,
	}, nil
}

func toVocabularyTag(item repository.VocabularyTagItem) (openapi.VocabularyTag, error) {
	id, err := parseUUID(item.VocabularyTagID)
	if err != nil {
		return openapi.VocabularyTag{}, fmt.Errorf("vocabularyTagId: %w", err)
	}
	return openapi.VocabularyTag{VocabularyTagId: &id, VocabularyTag: item.VocabularyTag, Order: item.Order}, nil
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func parseOptionalUUID(s *string) (*uuid.UUID, error) {
	if s == nil {
		return nil, nil
	}
	id, err := uuid.Parse(*s)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func parseDate(s string) (openapi_types.Date, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return openapi_types.Date{}, err
	}
	return openapi_types.Date{Time: t}, nil
}

func parseOptionalDate(s *string) (*openapi_types.Date, error) {
	if s == nil {
		return nil, nil
	}
	d, err := parseDate(*s)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// dateTimeLayouts accepts what Kotlin's OffsetDateTime.toString() writes.
// It omits the seconds when they are zero (e.g. "2025-01-02T03:04+09:00").
var dateTimeLayouts = []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00"}

func parseDateTime(s string) (time.Time, error) {
	for _, layout := range dateTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date-time %q", s)
}

func ptr[T any](v T) *T { return &v }

// or returns v, or fallback when v is nil.
func or[T any](v, fallback *T) *T {
	if v != nil {
		return v
	}
	return fallback
}
