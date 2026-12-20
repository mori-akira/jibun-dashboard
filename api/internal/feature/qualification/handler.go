// Package qualification implements the Qualification API: the signed-in user's qualifications,
// with an optional certificate file kept in the user-assets bucket.
package qualification

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/qualification"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/storage"
)

type QualificationStore interface {
	FindByUserMatching(ctx context.Context, userID string, f repository.QualificationFilter) ([]repository.QualificationItem, error)
	GetByID(ctx context.Context, qualificationID string) (*repository.QualificationItem, error)
	Put(ctx context.Context, item repository.QualificationItem) error
	Delete(ctx context.Context, userID, qualificationID string) error
}

// AssetStore keeps the certificate files.
type AssetStore interface {
	CopyUploadToAsset(ctx context.Context, assetType storage.AssetType, userID, fileID string) error
	DeleteAsset(ctx context.Context, assetType storage.AssetType, userID, assetID string) error
}

type Deps struct {
	Qualifications QualificationStore
	Assets         AssetStore
	NewID          func() uuid.UUID
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	if deps.NewID == nil {
		deps.NewID = uuid.New
	}
	return &Handler{Deps: deps}
}

// Register mounts the Qualification routes on mux under basePath (e.g. "/api/v1").
func Register(mux *http.ServeMux, basePath string, h *Handler) {
	strict := gen.NewStrictHandlerWithOptions(h, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  apperror.WriteRequestError,
		ResponseErrorHandlerFunc: apperror.WriteResponseError,
	})
	gen.HandlerWithOptions(strict, gen.StdHTTPServerOptions{
		BaseURL:          basePath,
		BaseRouter:       mux,
		ErrorHandlerFunc: apperror.WriteParamError,
	})
}

// Mount registers the Qualification routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewHandler(Deps{
		Qualifications: repository.NewQualificationRepository(deps.DynamoDB, deps.Config),
		Assets:         storage.New(deps.AWS, deps.Config),
	}))
}

// GetQualifications returns the user's qualifications that match the query, in ascending order.
func (h *Handler) GetQualifications(ctx context.Context, req gen.GetQualificationsRequestObject) (gen.GetQualificationsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	f := repository.QualificationFilter{
		QualificationName:  p.QualificationName,
		Organization:       p.Organization,
		AcquiredDateFrom:   formatDate(p.AcquiredDateFrom),
		AcquiredDateTo:     formatDate(p.AcquiredDateTo),
		ExpirationDateFrom: formatDate(p.ExpirationDateFrom),
		ExpirationDateTo:   formatDate(p.ExpirationDateTo),
	}
	if p.Status != nil {
		for _, s := range *p.Status {
			f.Statuses = append(f.Statuses, string(s))
		}
	}
	if p.Rank != nil {
		for _, r := range *p.Rank {
			f.Ranks = append(f.Ranks, string(r))
		}
	}
	items, err := h.Qualifications.FindByUserMatching(ctx, userID, f)
	if err != nil {
		return nil, err
	}
	list := make([]openapi.Qualification, 0, len(items))
	for _, item := range items {
		q, err := convert.Qualification(item)
		if err != nil {
			return nil, err
		}
		list = append(list, q)
	}
	return gen.GetQualifications200JSONResponse(list), nil
}

// PostQualifications creates a qualification with a new ID.
func (h *Handler) PostQualifications(ctx context.Context, req gen.PostQualificationsRequestObject) (gen.PostQualificationsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, apperror.BadRequest("Request body is required.")
	}
	id := h.NewID()
	if err := h.save(ctx, toItem(*req.Body, userID, id.String()), nil); err != nil {
		return nil, err
	}
	return gen.PostQualifications201JSONResponse(openapi.QualificationId{QualificationId: &id}), nil
}

func (h *Handler) GetQualificationsById(ctx context.Context, req gen.GetQualificationsByIdRequestObject) (gen.GetQualificationsByIdResponseObject, error) {
	item, err := h.findOwn(ctx, req.QualificationId)
	if err != nil {
		return nil, err
	}
	q, err := convert.Qualification(*item)
	if err != nil {
		return nil, err
	}
	return gen.GetQualificationsById200JSONResponse(q), nil
}

// PutQualificationsById replaces the user's qualification.
func (h *Handler) PutQualificationsById(ctx context.Context, req gen.PutQualificationsByIdRequestObject) (gen.PutQualificationsByIdResponseObject, error) {
	if req.Body == nil {
		return nil, apperror.BadRequest("Request body is required.")
	}
	existing, err := h.findOwn(ctx, req.QualificationId)
	if err != nil {
		return nil, err
	}
	if err := h.save(ctx, toItem(*req.Body, existing.UserID, existing.QualificationID), existing); err != nil {
		return nil, err
	}
	return gen.PutQualificationsById200JSONResponse(openapi.QualificationId{QualificationId: &req.QualificationId}), nil
}

// DeleteQualificationsById deletes the user's qualification and its certificate file.
func (h *Handler) DeleteQualificationsById(ctx context.Context, req gen.DeleteQualificationsByIdRequestObject) (gen.DeleteQualificationsByIdResponseObject, error) {
	existing, err := h.findOwn(ctx, req.QualificationId)
	if err != nil {
		return nil, err
	}
	if err := h.Qualifications.Delete(ctx, existing.UserID, existing.QualificationID); err != nil {
		return nil, err
	}
	if id := existing.CertificationAssetID; id != nil {
		if err := h.Assets.DeleteAsset(ctx, storage.QualificationCertifications, existing.UserID, *id); err != nil {
			return nil, err
		}
	}
	return gen.DeleteQualificationsById204Response{}, nil
}

// findOwn returns the qualification, or a 404 when it does not exist or belongs to another user.
func (h *Handler) findOwn(ctx context.Context, id openapi_types.UUID) (*repository.QualificationItem, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.Qualifications.GetByID(ctx, id.String())
	if err != nil {
		return nil, err
	}
	if item == nil || item.UserID != userID {
		return nil, apperror.NotFound("Qualification not found.")
	}
	return item, nil
}

// save writes the item. When its certificate changes, it first copies the new file from the uploads
// bucket into the user-assets bucket, and deletes the old one, as in back/.
func (h *Handler) save(ctx context.Context, item repository.QualificationItem, existing *repository.QualificationItem) error {
	var oldID *string
	if existing != nil {
		oldID = existing.CertificationAssetID
	}
	newID := item.CertificationAssetID
	if !equal(newID, oldID) {
		if newID != nil {
			if err := h.Assets.CopyUploadToAsset(ctx, storage.QualificationCertifications, item.UserID, *newID); err != nil {
				return err
			}
		}
		if oldID != nil {
			if err := h.Assets.DeleteAsset(ctx, storage.QualificationCertifications, item.UserID, *oldID); err != nil {
				return err
			}
		}
	}
	return h.Qualifications.Put(ctx, item)
}

func toItem(b openapi.QualificationBase, userID, qualificationID string) repository.QualificationItem {
	item := repository.QualificationItem{
		QualificationID:   qualificationID,
		UserID:            userID,
		Order:             b.Order,
		QualificationName: b.QualificationName,
		Abbreviation:      b.Abbreviation,
		Version:           b.Version,
		Status:            string(b.Status),
		Rank:              string(b.Rank),
		Organization:      b.Organization,
		AcquiredDate:      formatDate(b.AcquiredDate),
		ExpirationDate:    formatDate(b.ExpirationDate),
		OfficialURL:       b.OfficialUrl,
		CertificationURL:  b.CertificationUrl,
		BadgeURL:          b.BadgeUrl,
	}
	if b.CertificationAssetId != nil {
		id := b.CertificationAssetId.String()
		item.CertificationAssetID = &id
	}
	return item
}

func formatDate(d *openapi_types.Date) *string {
	if d == nil {
		return nil
	}
	s := d.Format(convert.DateLayout)
	return &s
}

func equal(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
