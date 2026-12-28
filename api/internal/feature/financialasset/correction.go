package financialasset

import (
	"fmt"
	"slices"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// correctHoldings replaces what each account holds of the security in its current snapshot, and returns
// the snapshots to write. details must cover exactly the accounts that hold the security, so that none is
// dropped or added by mistake.
//
// The snapshots keep their updatedAt, which the front shows as the time of the import.
func (p *portfolio) correctHoldings(securityID, today string, details []openapi.FinancialAssetHoldingDetail) ([]repository.FinancialAssetSnapshotItem, error) {
	byAccount := map[string][]openapi.FinancialAssetHoldingDetail{}
	for _, d := range details {
		account := string(d.Account)
		if slices.ContainsFunc(byAccount[account], func(o openapi.FinancialAssetHoldingDetail) bool { return o.DepositType == d.DepositType }) {
			return nil, apperror.BadRequest(fmt.Sprintf("Holding is duplicated: %s (%s)", d.Account, d.DepositType))
		}
		byAccount[account] = append(byAccount[account], d)
	}

	ofSecurity := func(h repository.FinancialAssetHolding) bool { return h.SecurityID == securityID }
	var out []repository.FinancialAssetSnapshotItem
	for account, list := range p.snapshots {
		snapshot, ok := latest(list, today, func(s repository.FinancialAssetSnapshotItem) string { return s.BaseDate })
		if !ok {
			continue
		}
		i := slices.IndexFunc(snapshot.Holdings, ofSecurity)
		if i < 0 {
			continue
		}
		corrected, ok := byAccount[account]
		if !ok {
			return nil, apperror.BadRequest(fmt.Sprintf("Details of the account are missing: %s", account))
		}
		delete(byAccount, account)

		// The price date tells which price came with the snapshot. It is the same for every holding of a security.
		priceDate := snapshot.Holdings[i].PriceDate
		replaced := make([]repository.FinancialAssetHolding, 0, len(corrected))
		for _, d := range corrected {
			replaced = append(replaced, repository.FinancialAssetHolding{
				SecurityID:  securityID,
				DepositType: string(d.DepositType),
				Quantity:    d.Quantity,
				UnitCost:    d.UnitCost,
				PriceDate:   priceDate,
			})
		}
		others := slices.DeleteFunc(slices.Clone(snapshot.Holdings), ofSecurity)
		snapshot.Holdings = slices.Insert(others, i, replaced...)
		out = append(out, snapshot)
	}
	if len(out) == 0 {
		return nil, apperror.NotFound("Holding not found.")
	}
	for account := range byAccount {
		return nil, apperror.BadRequest(fmt.Sprintf("Account does not hold the security: %s", account))
	}
	return out, nil
}

// correctPrice returns today's price to write, or nil when it is the price already in use:
// rewriting that one would hide a newer price of the official API.
func (p *portfolio) correctPrice(userID, securityID, today, now string, price float64) *repository.FinancialAssetPriceItem {
	current, ok := latest(p.prices[securityID], today, func(i repository.FinancialAssetPriceItem) string { return i.PriceDate })
	if ok && current.Price == price {
		return nil
	}
	return &repository.FinancialAssetPriceItem{
		UserID:     userID,
		PriceKey:   repository.FinancialAssetPriceKey(securityID, today),
		SecurityID: securityID,
		PriceDate:  today,
		Price:      price,
		Source:     sourceManual,
		UpdatedAt:  now,
	}
}
