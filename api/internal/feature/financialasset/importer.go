package financialasset

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

const (
	sourceCSV    = string(openapi.Csv)
	sourceMUFG   = string(openapi.Mufg)
	sourceManual = string(openapi.Manual)
)

// securityNamespace makes the securityId depend only on the user and the matchKey, so two imports that add
// the same security at the same time write the same item instead of two.
var securityNamespace = uuid.MustParse("6f1c1c0e-5a0b-4c5e-9d55-0d1a5f0f7a10")

// buildImport turns the uploaded holdings into the items to write. previous is the snapshot being replaced, if any.
func buildImport(
	userID, account, baseDate, now string,
	holdings []openapi.FinancialAssetSnapshotHolding,
	snapshots []repository.FinancialAssetSnapshotItem,
	securities []repository.FinancialAssetSecurityItem,
	prices []repository.FinancialAssetPriceItem,
) (repository.FinancialAssetImport, error) {
	var none repository.FinancialAssetImport
	byMatchKey := make(map[string]repository.FinancialAssetSecurityItem, len(securities))
	for _, s := range securities {
		byMatchKey[s.MatchKey] = s
	}
	fromAPI := map[string]bool{}
	for _, p := range prices {
		fromAPI[p.PriceKey] = p.Source == sourceMUFG
	}

	in := repository.FinancialAssetImport{Snapshot: repository.FinancialAssetSnapshotItem{
		UserID:      userID,
		SnapshotKey: repository.FinancialAssetSnapshotKey(account, baseDate),
		Account:     account,
		BaseDate:    baseDate,
		Holdings:    make([]repository.FinancialAssetHolding, 0, len(holdings)),
		CreatedAt:   now,
		UpdatedAt:   now,
	}}
	seenHoldings := map[[2]string]bool{}
	seenPrices := map[string]float64{}
	for _, h := range holdings {
		key := matchKey(h.Code, h.Name)
		if key == "" {
			return none, apperror.BadRequest("Holding must have a name or a code.")
		}
		if id := [2]string{key, string(h.DepositType)}; seenHoldings[id] {
			return none, apperror.BadRequest(fmt.Sprintf("Holding is duplicated: %s (%s)", h.Name, h.DepositType))
		} else {
			seenHoldings[id] = true
		}
		security, ok := byMatchKey[key]
		if !ok {
			security = newSecurity(userID, key, now, h)
			byMatchKey[key] = security
			in.NewSecurities = append(in.NewSecurities, security)
		}
		// The unit of quantity and prices follows the asset type. The type itself may have been corrected since.
		if security.PriceUnit != priceUnit(string(h.AssetType)) {
			return none, apperror.BadRequest(fmt.Sprintf("Asset type %s does not match the registered security: %s", h.AssetType, h.Name))
		}
		priceDate := baseDate
		if h.PriceDate != nil {
			priceDate = h.PriceDate.Format(convert.DateLayout)
		}
		if priceDate > baseDate {
			return none, apperror.BadRequest(fmt.Sprintf("Price date must not be after the base date: %s", h.Name))
		}
		in.Snapshot.Holdings = append(in.Snapshot.Holdings, repository.FinancialAssetHolding{
			SecurityID:  security.SecurityID,
			DepositType: string(h.DepositType),
			Quantity:    h.Quantity,
			UnitCost:    h.UnitCost,
			PriceDate:   priceDate,
		})
		priceKey := repository.FinancialAssetPriceKey(security.SecurityID, priceDate)
		if price, ok := seenPrices[priceKey]; ok {
			if price != h.Price {
				return none, apperror.BadRequest(fmt.Sprintf("Prices of the same security differ: %s", h.Name))
			}
			continue
		}
		seenPrices[priceKey] = h.Price
		// A price from the official API takes precedence over the CSV.
		if fromAPI[priceKey] {
			continue
		}
		in.Prices = append(in.Prices, repository.FinancialAssetPriceItem{
			UserID:     userID,
			PriceKey:   priceKey,
			SecurityID: security.SecurityID,
			PriceDate:  priceDate,
			Price:      h.Price,
			Source:     sourceCSV,
			UpdatedAt:  now,
		})
	}

	remaining := []repository.FinancialAssetSnapshotItem{in.Snapshot}
	var previous *repository.FinancialAssetSnapshotItem
	for _, s := range snapshots {
		if s.SnapshotKey == in.Snapshot.SnapshotKey {
			previous = &s
			in.Snapshot.CreatedAt = s.CreatedAt
			continue
		}
		remaining = append(remaining, s)
	}
	if previous != nil {
		in.StalePrices = stalePrices(*previous, remaining, prices)
	}
	return in, nil
}

// stalePrices returns the CSV prices imported with the removed snapshot that no remaining snapshot was imported with.
// Snapshots share a price when, for example, two imports in a row carry a fund price of the same date.
func stalePrices(
	removed repository.FinancialAssetSnapshotItem,
	remaining []repository.FinancialAssetSnapshotItem,
	prices []repository.FinancialAssetPriceItem,
) []repository.FinancialAssetPriceItem {
	candidates := map[string]bool{}
	for _, h := range removed.Holdings {
		candidates[repository.FinancialAssetPriceKey(h.SecurityID, h.PriceDate)] = true
	}
	for _, s := range remaining {
		for _, h := range s.Holdings {
			delete(candidates, repository.FinancialAssetPriceKey(h.SecurityID, h.PriceDate))
		}
	}
	var out []repository.FinancialAssetPriceItem
	for _, p := range prices {
		if candidates[p.PriceKey] && p.Source == sourceCSV {
			out = append(out, p)
		}
	}
	return out
}

func newSecurity(userID, key, now string, h openapi.FinancialAssetSnapshotHolding) repository.FinancialAssetSecurityItem {
	return repository.FinancialAssetSecurityItem{
		UserID:      userID,
		SecurityID:  uuid.NewSHA1(securityNamespace, []byte(userID+"\n"+key)).String(),
		MatchKey:    key,
		Code:        h.Code,
		Name:        strings.TrimSpace(h.Name),
		AssetType:   string(h.AssetType),
		PriceUnit:   priceUnit(string(h.AssetType)),
		PriceSource: sourceCSV,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// matchKey identifies a security across imports and accounts: by its code, or by its name when it has none (funds).
// Names are compared without the differences in character width and spacing.
func matchKey(code *string, name string) string {
	if code != nil {
		if c := normalize(*code); c != "" {
			return "code:" + strings.ToUpper(c)
		}
	}
	if n := normalize(name); n != "" {
		return "name:" + n
	}
	return ""
}

func normalize(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, norm.NFKC.String(s))
}

// priceUnit is the quantity that prices are quoted for: a fund's are per 10,000 units.
func priceUnit(assetType string) int {
	if assetType == string(openapi.Fund) {
		return 10000
	}
	return 1
}
