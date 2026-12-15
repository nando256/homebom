package v1

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/hay-kot/httpkit/server"
	"github.com/rs/zerolog/log"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
	"gocloud.dev/blob"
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

func buildImageMimeByExt(ext string) (string, bool) {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg":
		return "image/jpeg", true
	case ".png":
		return "image/png", true
	case ".webp":
		return "image/webp", true
	case ".gif":
		return "image/gif", true
	case ".bmp":
		return "image/bmp", true
	case ".avif":
		return "image/avif", true
	case ".heic":
		return "image/heic", true
	case ".jxl":
		return "image/jxl", true
	default:
		return "", false
	}
}

// HandleBuildsImageUpload godoc
//
//	@Summary	Upload Build Image
//	@Tags		Builds
//	@Accept		multipart/form-data
//	@Produce	json
//	@Param		id		path		string	true	"Build ID"
//	@Param		file	formData	file	true	"Image file"
//	@Success	200		{object}	repo.BuildOut
//	@Router		/v1/builds/{id}/image [POST]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsImageUpload() errchain.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := ctrl.routeID(r)
		if err != nil {
			return err
		}

		if err := r.ParseMultipartForm(ctrl.maxUploadSize << 20); err != nil {
			return multipartFormError(err)
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			return validate.NewFieldErrors().Append("file", "file is required")
		}
		defer func() { _ = file.Close() }()

		ext := strings.ToLower(filepath.Ext(header.Filename))
		mimeType, ok := buildImageMimeByExt(ext)
		if !ok {
			return validate.NewFieldErrors().Append("file", "unsupported image format")
		}

		ctx := services.NewContext(r.Context())
		if _, err := ctrl.repo.Builds.GetOne(ctx, ctx.GID, id); err != nil {
			return err
		}

		relPath := fmt.Sprintf("builds/%s/%s%s", id.String(), uuid.NewString(), ext)
		bucket, err := blob.OpenBucket(ctx, ctrl.repo.Attachments.GetConnString())
		if err != nil {
			return validate.NewRequestError(err, http.StatusInternalServerError)
		}
		defer func() { _ = bucket.Close() }()

		bw, err := bucket.NewWriter(ctx, ctrl.repo.Attachments.GetFullPath(relPath), nil)
		if err != nil {
			return validate.NewRequestError(err, http.StatusInternalServerError)
		}
		if _, err := io.Copy(bw, file); err != nil {
			_ = bw.Close()
			return validate.NewRequestError(err, http.StatusInternalServerError)
		}
		if err := bw.Close(); err != nil {
			return validate.NewRequestError(err, http.StatusInternalServerError)
		}

		oldPath, out, err := ctrl.repo.Builds.SetImageInfo(ctx, ctx.GID, id, relPath, mimeType)
		if err != nil {
			_ = bucket.Delete(ctx, ctrl.repo.Attachments.GetFullPath(relPath))
			return err
		}
		if oldPath != "" && oldPath != relPath {
			if delErr := bucket.Delete(ctx, ctrl.repo.Attachments.GetFullPath(oldPath)); delErr != nil {
				log.Warn().Err(delErr).Str("path", oldPath).Msg("failed to delete previous build image")
			}
		}

		return server.JSON(w, http.StatusOK, out)
	}
}

// HandleBuildsImageGet godoc
//
//	@Summary	Get Build Image
//	@Tags		Builds
//	@Produce	application/octet-stream
//	@Param		id	path	string	true	"Build ID"
//	@Success	200	{file}	file
//	@Router		/v1/builds/{id}/image [GET]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsImageGet() errchain.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := ctrl.routeID(r)
		if err != nil {
			return err
		}
		ctx := services.NewContext(r.Context())
		relPath, mimeType, err := ctrl.repo.Builds.GetImageInfo(ctx, ctx.GID, id)
		if err != nil {
			return err
		}

		bucket, err := blob.OpenBucket(ctx, ctrl.repo.Attachments.GetConnString())
		if err != nil {
			return validate.NewRequestError(err, http.StatusInternalServerError)
		}
		defer func() { _ = bucket.Close() }()

		reader, err := bucket.NewReader(ctx, ctrl.repo.Attachments.GetFullPath(relPath), nil)
		if err != nil {
			return validate.NewRequestError(err, http.StatusNotFound)
		}
		defer func() { _ = reader.Close() }()

		w.Header().Set("Content-Type", mimeType)
		w.Header().Set("Content-Disposition", "inline")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, max-age=300")
		_, _ = io.Copy(w, reader)
		return nil
	}
}

// HandleBuildsImageDelete godoc
//
//	@Summary	Delete Build Image
//	@Tags		Builds
//	@Produce	json
//	@Param		id	path		string	true	"Build ID"
//	@Success	200	{object}	repo.BuildOut
//	@Router		/v1/builds/{id}/image [DELETE]
//	@Security	Bearer
func (ctrl *V1Controller) HandleBuildsImageDelete() errchain.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := ctrl.routeID(r)
		if err != nil {
			return err
		}
		ctx := services.NewContext(r.Context())
		oldPath, out, err := ctrl.repo.Builds.ClearImageInfo(ctx, ctx.GID, id)
		if err != nil {
			return err
		}
		if oldPath != "" {
			bucket, err := blob.OpenBucket(ctx, ctrl.repo.Attachments.GetConnString())
			if err == nil {
				defer func() { _ = bucket.Close() }()
				_ = bucket.Delete(ctx, ctrl.repo.Attachments.GetFullPath(oldPath))
			}
		}
		return server.JSON(w, http.StatusOK, out)
	}
}
