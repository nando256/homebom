package v1

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
)

// HandleItemPurchasesGet godoc
//
//	@Summary	Get Purchase History for Item
//	@Tags		Purchases
//	@Produce	json
//	@Param		id	path		string	true	"Item ID"
//	@Success	200	{object}	repo.PurchaseEntriesResponse
//	@Router		/v1/items/{id}/purchases [GET]
//	@Security	Bearer
func (ctrl *V1Controller) HandleItemPurchasesGet() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (repo.PurchaseEntriesResponse, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.PurchaseEntries.GetByItemID(r.Context(), auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleItemPurchaseCreate godoc
//
//	@Summary	Add Purchase Entry to Item
//	@Tags		Purchases
//	@Produce	json
//	@Param		id		path		string						true	"Item ID"
//	@Param		payload	body		repo.PurchaseEntryCreate	true	"Purchase Data"
//	@Success	201		{object}	repo.PurchaseEntriesResponse
//	@Router		/v1/items/{id}/purchases [POST]
//	@Security	Bearer
func (ctrl *V1Controller) HandleItemPurchaseCreate() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID, body repo.PurchaseEntryCreate) (repo.PurchaseEntriesResponse, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.PurchaseEntries.Create(r.Context(), auth.GID, ID, body)
	}

	return adapters.ActionID("id", fn, http.StatusCreated)
}

// HandlePurchaseUpdate godoc
//
//	@Summary	Update Purchase Entry
//	@Tags		Purchases
//	@Produce	json
//	@Param		id		path		string						true	"Purchase Entry ID"
//	@Param		payload	body		repo.PurchaseEntryUpdate	true	"Purchase Data"
//	@Success	200		{object}	repo.PurchaseEntriesResponse
//	@Router		/v1/purchases/{id} [PUT]
//	@Security	Bearer
func (ctrl *V1Controller) HandlePurchaseUpdate() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID, body repo.PurchaseEntryUpdate) (repo.PurchaseEntriesResponse, error) {
		auth := services.NewContext(r.Context())
		body.ID = ID
		return ctrl.repo.PurchaseEntries.Update(r.Context(), auth.GID, body)
	}

	return adapters.ActionID("id", fn, http.StatusOK)
}

// HandlePurchaseDelete godoc
//
//	@Summary	Delete Purchase Entry
//	@Tags		Purchases
//	@Produce	json
//	@Param		id			path	string	true	"Purchase Entry ID"
//	@Param		adjustStock	query	bool	false	"Subtract deleted quantity from item stock (default true)"
//	@Success	204
//	@Router		/v1/purchases/{id} [DELETE]
//	@Security	Bearer
func (ctrl *V1Controller) HandlePurchaseDelete() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (any, error) {
		auth := services.NewContext(r.Context())
		adjustStock := true
		if raw := r.URL.Query().Get("adjustStock"); raw != "" {
			adjustStock = queryBool(raw)
		}
		err := ctrl.repo.PurchaseEntries.Delete(r.Context(), auth.GID, ID, adjustStock)
		return nil, err
	}

	return adapters.CommandID("id", fn, http.StatusNoContent)
}
