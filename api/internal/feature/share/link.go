package share

import (
	"context"
	"fmt"
	"slices"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// jst decides the expiry date. Japan has no daylight saving time, so a fixed offset is enough
// and the Lambda does not need the time zone database.
var jst = time.FixedZone("Asia/Tokyo", 9*60*60)

// validateToken returns the shared link when the token exists and has not expired.
// A link expires at the end of its expiresAt date in JST.
func (h *Handler) validateToken(ctx context.Context, token string) (*repository.SharedLinkItem, error) {
	link, err := h.SharedLinks.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if link == nil {
		return nil, apperror.NotFound("Token not found.")
	}
	expiresAt, err := time.Parse(convert.DateLayout, link.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("parse expiresAt of shared link: %w", err)
	}
	if today(h.Now()).After(expiresAt) {
		return nil, apperror.Gone("Token has expired.")
	}
	return link, nil
}

// validateTokenFor also requires that the link shares the given data type.
func (h *Handler) validateTokenFor(ctx context.Context, token string, dataType openapi.SharedLinkBaseDataTypes) (*repository.SharedLinkItem, error) {
	link, err := h.validateToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(link.DataTypes, string(dataType)) {
		return nil, apperror.Forbidden(fmt.Sprintf("Data type '%s' is not included in this share link.", dataType))
	}
	return link, nil
}

// today returns the current date in JST as midnight UTC, comparable with dates parsed by time.Parse.
func today(now time.Time) time.Time {
	y, m, d := now.In(jst).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func toSharedLinkBase(item *repository.SharedLinkItem) openapi.SharedLinkBase {
	types := make([]openapi.SharedLinkBaseDataTypes, 0, len(item.DataTypes))
	for _, t := range item.DataTypes {
		types = append(types, openapi.SharedLinkBaseDataTypes(t))
	}
	// validateToken has already parsed expiresAt, so the error cannot happen here.
	expiresAt, _ := time.Parse(convert.DateLayout, item.ExpiresAt)
	return openapi.SharedLinkBase{DataTypes: types, ExpiresAt: openapi_types.Date{Time: expiresAt}}
}
