package repository

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// transactDB records the transactions and fails the one numbered failAt (from 1).
type transactDB struct {
	DynamoDB
	transactions [][]types.TransactWriteItem
	failAt       int
}

func (d *transactDB) TransactWriteItems(_ context.Context, in *dynamodb.TransactWriteItemsInput, _ ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error) {
	d.transactions = append(d.transactions, in.TransactItems)
	if len(d.transactions) == d.failAt {
		return nil, errors.New("canceled")
	}
	return &dynamodb.TransactWriteItemsOutput{}, nil
}

func newImport(n int) FinancialAssetImport {
	in := FinancialAssetImport{
		Snapshot:    FinancialAssetSnapshotItem{UserID: "user-1", SnapshotKey: "sbi#2026-01-01"},
		StalePrices: []FinancialAssetPriceItem{{UserID: "user-1", PriceKey: "stale"}},
	}
	for i := range n {
		id := strconv.Itoa(i)
		in.NewSecurities = append(in.NewSecurities, FinancialAssetSecurityItem{UserID: "user-1", SecurityID: id})
		in.Prices = append(in.Prices, FinancialAssetPriceItem{UserID: "user-1", PriceKey: id})
	}
	return in
}

func TestSaveImport(t *testing.T) {
	const snapshots = "app-test-financial-asset-snapshots"
	repo := func(db DynamoDB) *FinancialAssetRepository {
		return NewFinancialAssetRepository(db, config.Config{AppName: "app", EnvName: "test"})
	}

	t.Run("one transaction for up to 100 writes", func(t *testing.T) {
		db := &transactDB{}
		if err := repo(db).SaveImport(context.Background(), newImport(49)); err != nil {
			t.Fatal(err)
		}
		if len(db.transactions) != 1 || len(db.transactions[0]) != 100 {
			t.Errorf("got %d transactions, want 1 of 100 writes", len(db.transactions))
		}
	})

	t.Run("a larger import writes the snapshot last", func(t *testing.T) {
		db := &transactDB{failAt: 2}
		if err := repo(db).SaveImport(context.Background(), newImport(60)); err == nil {
			t.Fatal("want the error of the failed transaction")
		}
		if len(db.transactions) != 2 {
			t.Fatalf("got %d transactions, want 2", len(db.transactions))
		}
		for _, w := range db.transactions[0] {
			if w.Put == nil || *w.Put.TableName == snapshots {
				t.Fatal("the first transaction must only put securities and prices")
			}
		}
		last := db.transactions[1]
		if p := last[len(last)-2].Put; p == nil || *p.TableName != snapshots || last[len(last)-1].Delete == nil {
			t.Error("want the snapshot, then the stale price, at the end")
		}
	})
}

func TestSaveHoldings(t *testing.T) {
	for name, price := range map[string]*FinancialAssetPriceItem{"with a price": {UserID: "user-1", PriceKey: "p"}, "without a price": nil} {
		t.Run(name, func(t *testing.T) {
			db := &transactDB{}
			repo := NewFinancialAssetRepository(db, config.Config{AppName: "app", EnvName: "test"})
			if err := repo.SaveHoldings(context.Background(), []FinancialAssetSnapshotItem{{SnapshotKey: "a"}, {SnapshotKey: "b"}}, price); err != nil {
				t.Fatal(err)
			}
			want := []string{"app-test-financial-asset-snapshots", "app-test-financial-asset-snapshots"}
			if price != nil {
				want = append(want, "app-test-financial-asset-prices")
			}
			if len(db.transactions) != 1 || len(db.transactions[0]) != len(want) {
				t.Fatalf("transactions = %v, want one of %d writes", db.transactions, len(want))
			}
			for i, w := range db.transactions[0] {
				if *w.Put.TableName != want[i] {
					t.Errorf("write %d goes to %s, want %s", i, *w.Put.TableName, want[i])
				}
			}
		})
	}
}
