package repository

import (
	"context"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// I18nItem is an item of the resources-i18n table. Partition key: localeCode, sort key: messageKey.
type I18nItem struct {
	LocaleCode string `dynamodbav:"localeCode"`
	MessageKey string `dynamodbav:"messageKey"`
	Message    string `dynamodbav:"message"`
}

type I18nRepository struct {
	db    DynamoDB
	table string
}

func NewI18nRepository(db DynamoDB, cfg config.Config) *I18nRepository {
	return &I18nRepository{db: db, table: cfg.TableName("resources-i18n")}
}

// FindByLocale returns every message of the locale.
func (r *I18nRepository) FindByLocale(ctx context.Context, localeCode string) ([]I18nItem, error) {
	return queryAll[I18nItem](ctx, r.db, byPartitionKey(r.table, "", "localeCode", localeCode))
}
