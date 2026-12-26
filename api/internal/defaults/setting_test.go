package defaults

import (
	"reflect"
	"testing"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

func TestSetting(t *testing.T) {
	def := Setting(nil)
	if def.Salary.FinancialYearStartMonth != 4 || len(def.Salary.CompareDataColors) != 3 || def.FinancialAsset.FundColor != "#1BAF7A" || def.Qualification.RankDColor != "#F0B100" {
		t.Errorf("default = %+v", def)
	}

	item := SettingItem("user-1")
	if got := Setting(&item); !reflect.DeepEqual(got, def) {
		t.Errorf("the default item converts to %+v, want %+v", got, def)
	}

	partial := repository.SettingItem{
		Salary:         &repository.SalarySetting{TransitionItemCount: ptr(9)},
		FinancialAsset: &repository.FinancialAssetSetting{EtfColor: ptr("#111111")},
		Qualification:  &repository.QualificationSetting{RankAColor: ptr("#000000")},
	}
	got := Setting(&partial)
	if got.Salary.TransitionItemCount != 9 || got.Salary.FinancialYearStartMonth != 4 ||
		got.FinancialAsset.EtfColor != "#111111" || got.FinancialAsset.StockColor != "#2A78D6" ||
		got.Qualification.RankAColor != "#000000" || got.Qualification.RankBColor != "#18CB56" ||
		!reflect.DeepEqual(got.Salary.CompareDataColors, def.Salary.CompareDataColors) {
		t.Errorf("partial = %+v", got)
	}

	// Each call returns its own slice, so a caller cannot change the defaults.
	def.Salary.CompareDataColors[0] = "#FFFFFF"
	if Setting(nil).Salary.CompareDataColors[0] != "#EEBB44" {
		t.Error("the default colors were changed through a returned slice")
	}
}
