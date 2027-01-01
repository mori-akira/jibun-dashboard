// Package convert converts DynamoDB items to API models, for the features that return the same models.
package convert

import (
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// An item that breaks an invariant (an ID that is not a UUID, a malformed date) is reported as an error,
// which becomes a 500 response.

// payslipEntry has the same definition as the anonymous struct of openapi.PayslipData.Data,
// so the two types are identical and assignable.
type payslipEntry = struct {
	Data float64 `json:"data"`
	Key  string  `json:"key"`
}

func Salary(item repository.SalaryItem) (openapi.Salary, error) {
	id, err := parseUUID(item.SalaryID)
	if err != nil {
		return openapi.Salary{}, fmt.Errorf("salaryId: %w", err)
	}
	targetDate, err := ParseDate(item.TargetDate)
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

func Qualification(item repository.QualificationItem) (openapi.Qualification, error) {
	id, err := parseUUID(item.QualificationID)
	if err != nil {
		return openapi.Qualification{}, fmt.Errorf("qualificationId: %w", err)
	}
	acquired, err := ParseOptionalDate(item.AcquiredDate)
	if err != nil {
		return openapi.Qualification{}, fmt.Errorf("acquiredDate of qualification %s: %w", item.QualificationID, err)
	}
	expiration, err := ParseOptionalDate(item.ExpirationDate)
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

func Vocabulary(item repository.VocabularyItem, tagByID map[string]repository.VocabularyTagItem) (openapi.Vocabulary, error) {
	id, err := parseUUID(item.VocabularyID)
	if err != nil {
		return openapi.Vocabulary{}, fmt.Errorf("vocabularyId: %w", err)
	}
	created, err := ParseDateTime(item.CreatedDateTime)
	if err != nil {
		return openapi.Vocabulary{}, fmt.Errorf("createdDateTime of vocabulary %s: %w", item.VocabularyID, err)
	}
	updated, err := ParseDateTime(item.UpdatedDateTime)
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
		tag, err := VocabularyTag(t)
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

func VocabularyTag(item repository.VocabularyTagItem) (openapi.VocabularyTag, error) {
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

// DateLayout is the format of a date stored as a string (yyyy-MM-dd).
const DateLayout = "2006-01-02"

// jst decides what today is. It is fixed, so it does not need the time zone database in the Lambda.
var jst = time.FixedZone("JST", 9*60*60)

// Today returns the date in Japan.
func Today(now time.Time) string { return now.In(jst).Format(DateLayout) }

func ParseDate(s string) (openapi_types.Date, error) {
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return openapi_types.Date{}, err
	}
	return openapi_types.Date{Time: t}, nil
}

func ParseOptionalDate(s *string) (*openapi_types.Date, error) {
	if s == nil {
		return nil, nil
	}
	d, err := ParseDate(*s)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// dateTimeLayouts also accepts timestamps without seconds, which some stored items have (e.g. "2025-01-02T03:04+09:00").
var dateTimeLayouts = []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00"}

// FormatDateTime writes a timestamp to store, in UTC.
// The batches read it with Python's datetime.fromisoformat (3.11+).
func FormatDateTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func ParseDateTime(s string) (time.Time, error) {
	for _, layout := range dateTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date-time %q", s)
}

// CheckResultFilter narrows the results of the vocabulary-check and cardbook-check batches.
// Nil and empty fields do not filter.
type CheckResultFilter struct {
	// CheckedAtFrom and CheckedAtTo compare the date part of checkedAt (yyyy-MM-dd), inclusive.
	CheckedAtFrom, CheckedAtTo *string
	Severities, Statuses       []string
}

// Match reports whether a result matches. A result without a severity (no issues found) never matches.
func (f CheckResultFilter) Match(checkedAt string, severity *string, status string) bool {
	if severity == nil {
		return false
	}
	day := checkedAt
	if len(day) > len(DateLayout) {
		day = day[:len(DateLayout)]
	}
	if f.CheckedAtFrom != nil && day < *f.CheckedAtFrom {
		return false
	}
	if f.CheckedAtTo != nil && day > *f.CheckedAtTo {
		return false
	}
	if f.Severities != nil && !slices.Contains(f.Severities, *severity) {
		return false
	}
	if f.Statuses != nil && !slices.Contains(f.Statuses, status) {
		return false
	}
	return true
}

// FormatOptionalDate writes a date parameter as stored (yyyy-MM-dd). Nil stays nil.
func FormatOptionalDate(d *openapi_types.Date) *string {
	if d == nil {
		return nil
	}
	s := d.Format(DateLayout)
	return &s
}

// EnumStrings converts a list of string enums. Nil stays nil, so that it does not filter.
func EnumStrings[T ~string](vs *[]T) []string {
	if vs == nil {
		return nil
	}
	out := make([]string, 0, len(*vs))
	for _, v := range *vs {
		out = append(out, string(v))
	}
	return out
}

// UUIDStrings converts a list of UUIDs. Nil becomes an empty list, so the attribute is always stored.
func UUIDStrings(vs *[]uuid.UUID) []string {
	out := []string{}
	if vs != nil {
		for _, v := range *vs {
			out = append(out, v.String())
		}
	}
	return out
}

// SortNewestFirst sorts the list by the time key, newest first. Equal keys keep their order.
func SortNewestFirst[T any](list []T, key func(T) time.Time) {
	slices.SortStableFunc(list, func(a, b T) int { return key(b).Compare(key(a)) })
}
