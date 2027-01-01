// Package defaults holds the default values that more than one feature uses.
package defaults

import (
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// Default setting values, for a user who has not saved a setting.
const (
	financialYearStartMonth = 4
	transitionItemCount     = 5
	stockColor              = "#2A78D6"
	etfColor                = "#EB6834"
	fundColor               = "#1BAF7A"
	rankAColor              = "#2B7FFF"
	rankBColor              = "#18CB56"
	rankCColor              = "#FF6900"
	rankDColor              = "#F0B100"
)

func compareDataColors() []string { return []string{"#EEBB44", "#EE88EE", "#44DDDD"} }

// SettingItem returns the default setting of a user, ready to be saved.
func SettingItem(userID string) repository.SettingItem {
	return repository.SettingItem{
		UserID: userID,
		Salary: &repository.SalarySetting{
			FinancialYearStartMonth: ptr(financialYearStartMonth),
			TransitionItemCount:     ptr(transitionItemCount),
			CompareDataColors:       compareDataColors(),
		},
		FinancialAsset: &repository.FinancialAssetSetting{
			StockColor: ptr(stockColor),
			EtfColor:   ptr(etfColor),
			FundColor:  ptr(fundColor),
		},
		Qualification: &repository.QualificationSetting{
			RankAColor: ptr(rankAColor),
			RankBColor: ptr(rankBColor),
			RankCColor: ptr(rankCColor),
			RankDColor: ptr(rankDColor),
		},
	}
}

// Setting converts a stored setting to the API model, filling in the default of each missing value.
// A nil item gives the default setting. The result has neither userId nor weight, because the public Share API
// returns it as it is; the Setting API adds them.
func Setting(item *repository.SettingItem) openapi.Setting {
	var salary repository.SalarySetting
	var financialAsset repository.FinancialAssetSetting
	var qualification repository.QualificationSetting
	if item != nil && item.Salary != nil {
		salary = *item.Salary
	}
	if item != nil && item.FinancialAsset != nil {
		financialAsset = *item.FinancialAsset
	}
	if item != nil && item.Qualification != nil {
		qualification = *item.Qualification
	}

	var s openapi.Setting
	s.Salary.FinancialYearStartMonth = or(salary.FinancialYearStartMonth, financialYearStartMonth)
	s.Salary.TransitionItemCount = or(salary.TransitionItemCount, transitionItemCount)
	s.Salary.CompareDataColors = salary.CompareDataColors
	if s.Salary.CompareDataColors == nil {
		s.Salary.CompareDataColors = compareDataColors()
	}
	s.FinancialAsset.StockColor = or(financialAsset.StockColor, stockColor)
	s.FinancialAsset.EtfColor = or(financialAsset.EtfColor, etfColor)
	s.FinancialAsset.FundColor = or(financialAsset.FundColor, fundColor)
	s.Qualification.RankAColor = or(qualification.RankAColor, rankAColor)
	s.Qualification.RankBColor = or(qualification.RankBColor, rankBColor)
	s.Qualification.RankCColor = or(qualification.RankCColor, rankCColor)
	s.Qualification.RankDColor = or(qualification.RankDColor, rankDColor)
	return s
}

func ptr[T any](v T) *T { return &v }

// or returns *v, or fallback when v is nil.
func or[T any](v *T, fallback T) T {
	if v == nil {
		return fallback
	}
	return *v
}
