package v1

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
)

// HandleBuildsGetAll godoc
//
//	@Summary	Get All Builds
//	@Tags		Builds
//	@Produce	json
//	@Success	200	{array}	repo.BuildSummary
//	@Router		/v1/builds [GET]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsGetAll() errchain.HandlerFunc {
	fn := func(r *http.Request) ([]repo.BuildSummary, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.Builds.GetAll(r.Context(), auth.GID)
	}

	return adapters.Command(fn, http.StatusOK)
}

// HandleBuildsCreate godoc
//
//	@Summary	Create Build
//	@Tags		Builds
//	@Produce	json
//	@Param		payload	body		repo.BuildCreate	true	"Build Data"
//	@Success	201		{object}	repo.BuildOut
//	@Router		/v1/builds [POST]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsCreate() errchain.HandlerFunc {
	fn := func(r *http.Request, body repo.BuildCreate) (repo.BuildOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.Builds.Create(r.Context(), auth.GID, body)
	}

	return adapters.Action(fn, http.StatusCreated)
}

// HandleBuildsGet godoc
//
//	@Summary	Get Build
//	@Tags		Builds
//	@Produce	json
//	@Param		id	path		string	true	"Build ID"
//	@Success	200	{object}	repo.BuildOut
//	@Router		/v1/builds/{id} [GET]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsGet() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (repo.BuildOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.Builds.GetOne(r.Context(), auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleBuildsUpdate godoc
//
//	@Summary	Update Build
//	@Tags		Builds
//	@Produce	json
//	@Param		id		path		string				true	"Build ID"
//	@Param		payload	body		repo.BuildUpdate	true	"Build Data"
//	@Success	200		{object}	repo.BuildOut
//	@Router		/v1/builds/{id} [PUT]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsUpdate() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID, body repo.BuildUpdate) (repo.BuildOut, error) {
		auth := services.NewContext(r.Context())
		body.ID = ID
		return ctrl.repo.Builds.Update(r.Context(), auth.GID, body)
	}

	return adapters.ActionID("id", fn, http.StatusOK)
}

// HandleBuildsDelete godoc
//
//	@Summary	Delete Build
//	@Tags		Builds
//	@Produce	json
//	@Param		id				path	string	true	"Build ID"
//	@Param		releaseStock	query	bool	false	"Restore consumed stock before deleting"
//	@Success	204
//	@Router		/v1/builds/{id} [DELETE]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsDelete() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (any, error) {
		auth := services.NewContext(r.Context())
		releaseStock := queryBool(r.URL.Query().Get("releaseStock"))
		err := ctrl.repo.Builds.Delete(r.Context(), auth.GID, ID, releaseStock)
		return nil, err
	}

	return adapters.CommandID("id", fn, http.StatusNoContent)
}

// HandleBuildsConsume godoc
//
//	@Summary	Consume Stock for Build
//	@Tags		Builds
//	@Produce	json
//	@Param		id		path		string	true	"Build ID"
//	@Param		force	query		bool	false	"Allow consuming even when available stock is insufficient"
//	@Success	200		{object}	repo.BuildOut
//	@Router		/v1/builds/{id}/consume [POST]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsConsume() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (repo.BuildOut, error) {
		auth := services.NewContext(r.Context())
		force := queryBool(r.URL.Query().Get("force"))
		return ctrl.repo.Builds.Consume(r.Context(), auth.GID, ID, force)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleBuildsRelease godoc
//
//	@Summary	Release Stock from Build
//	@Tags		Builds
//	@Produce	json
//	@Param		id	path		string	true	"Build ID"
//	@Success	200	{object}	repo.BuildOut
//	@Router		/v1/builds/{id}/release [POST]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsRelease() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (repo.BuildOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.Builds.Release(r.Context(), auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleItemBuildsGet godoc
//
//	@Summary	Get Builds Using Item
//	@Tags		Builds
//	@Produce	json
//	@Param		id	path		string	true	"Item ID"
//	@Success	200	{object}	repo.ItemBuildsResponse
//	@Router		/v1/items/{id}/builds [GET]
//	@Security	Bearer
func (ctrl *V1Controller) HandleItemBuildsGet() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (repo.ItemBuildsResponse, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.Builds.GetBuildsByItemID(r.Context(), auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}
