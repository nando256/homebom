package repo

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services/reporting/eventbus"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/attachment"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/build"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/builditem"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/entity"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/group"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
)

type BuildRepository struct {
	db  *ent.Client
	bus *eventbus.EventBus
}

type (
	BuildItemInput struct {
		ItemID   uuid.UUID `json:"itemId"   validate:"required"`
		Quantity int       `json:"quantity" validate:"required,gt=0"`
		Notes    string    `json:"notes"    validate:"max=1000"`
	}

	BuildCreate struct {
		Name        string           `json:"name"        validate:"required,min=1,max=255"`
		Description string           `json:"description" validate:"max=2500"`
		Status      string           `json:"status"      validate:"omitempty,oneof=draft built disassembled"`
		Items       []BuildItemInput `json:"items"       validate:"dive"`
	}

	BuildUpdate struct {
		ID          uuid.UUID         `json:"-"`
		Name        string            `json:"name"        validate:"required,min=1,max=255"`
		Description string            `json:"description" validate:"max=2500"`
		Status      string            `json:"status"      validate:"omitempty,oneof=draft built disassembled"`
		Items       *[]BuildItemInput `json:"items"       validate:"omitempty,dive"`
	}

	BuildItemOut struct {
		ID           uuid.UUID `json:"id"`
		ItemID       uuid.UUID `json:"itemId"`
		ItemName     string    `json:"itemName"`
		Manufacturer string    `json:"manufacturer"`
		ModelNumber  string    `json:"modelNumber"`
		Quantity     int       `json:"quantity"`
		InStock      float64   `json:"inStock"`
		Available    float64   `json:"available"`
		UsedInBuilds int       `json:"usedInBuilds"`
		TotalStock   float64   `json:"totalStock"`
		Shortage     float64   `json:"shortage"`
		UnitPrice    float64    `json:"unitPrice"`
		LineTotal    float64    `json:"lineTotal"`
		Notes        string     `json:"notes"`
		ImageID      *uuid.UUID `json:"imageId,omitempty"`
		ThumbnailID  *uuid.UUID `json:"thumbnailId,omitempty"`
	}

	BuildSummary struct {
		ID                uuid.UUID  `json:"id"`
		Name              string     `json:"name"`
		Description       string     `json:"description"`
		Status            string     `json:"status"`
		StockConsumed     bool       `json:"stockConsumed"`
		ConsumedAt        *time.Time `json:"consumedAt,omitempty"`
		ItemCount         int        `json:"itemCount"`
		TotalPartQuantity int        `json:"totalPartQuantity"`
		TotalCost         float64    `json:"totalCost"`
		HasShortage       bool       `json:"hasShortage"`
		ShortageCount     int        `json:"shortageCount"`
		BuildableCount    int        `json:"buildableCount"`
		HasImage          bool       `json:"hasImage"`
		ImageUpdatedAt    *time.Time `json:"imageUpdatedAt,omitempty"`
		CreatedAt         time.Time  `json:"createdAt"`
		UpdatedAt         time.Time  `json:"updatedAt"`
	}

	BuildOut struct {
		BuildSummary
		Items []BuildItemOut `json:"items"`
	}

	ItemBuildUsage struct {
		BuildID       uuid.UUID `json:"buildId"`
		BuildName     string    `json:"buildName"`
		Status        string    `json:"status"`
		StockConsumed bool      `json:"stockConsumed"`
		Quantity      int       `json:"quantity"`
		Notes         string    `json:"notes"`
		UpdatedAt     time.Time `json:"updatedAt"`
	}

	ItemBuildsResponse struct {
		ItemID            uuid.UUID        `json:"itemId"`
		BuildCount        int              `json:"buildCount"`
		TotalQuantity     int              `json:"totalQuantity"`
		ConsumedQuantity  int              `json:"consumedQuantity"`
		AvailableQuantity float64          `json:"availableQuantity"`
		TotalStock        float64          `json:"totalStock"`
		Builds            []ItemBuildUsage `json:"builds"`
	}
)

func (r *BuildRepository) publishMutationEvent(gid uuid.UUID) {
	if r.bus != nil {
		r.bus.Publish(eventbus.EventEntityMutation, eventbus.GroupMutationEvent{GID: gid})
	}
}

func validateBuildItemsInput(ctx context.Context, entityClient *ent.EntityClient, gid uuid.UUID, items []BuildItemInput) error {
	if len(items) == 0 {
		return nil
	}

	seen := make(map[uuid.UUID]struct{}, len(items))
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		if it.ItemID == uuid.Nil {
			return validate.NewRequestError(errors.New("itemId is required"), http.StatusBadRequest)
		}
		if it.Quantity <= 0 {
			return validate.NewRequestError(errors.New("quantity must be greater than 0"), http.StatusBadRequest)
		}
		if _, exists := seen[it.ItemID]; exists {
			return validate.NewRequestError(errors.New("duplicate itemId in build items"), http.StatusBadRequest)
		}
		seen[it.ItemID] = struct{}{}
		ids = append(ids, it.ItemID)
	}

	count, err := entityClient.Query().
		Where(entity.IDIn(ids...), entity.HasGroupWith(group.ID(gid))).
		Count(ctx)
	if err != nil {
		return err
	}
	if count != len(ids) {
		return &ent.NotFoundError{}
	}
	return nil
}

func buildItemsEqual(existing []*ent.BuildItem, incoming []BuildItemInput) bool {
	if len(existing) != len(incoming) {
		return false
	}

	existingMap := make(map[uuid.UUID]BuildItemInput, len(existing))
	for _, bi := range existing {
		existingMap[bi.EntityID] = BuildItemInput{
			ItemID:   bi.EntityID,
			Quantity: bi.Quantity,
			Notes:    bi.Notes,
		}
	}

	for _, in := range incoming {
		cur, ok := existingMap[in.ItemID]
		if !ok || cur.Quantity != in.Quantity || cur.Notes != in.Notes {
			return false
		}
	}
	return true
}

func (r *BuildRepository) consumedQuantitiesByEntity(ctx context.Context, gid uuid.UUID, entityIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	result := make(map[uuid.UUID]int)
	cleaned := dedupNonNil(entityIDs)
	if len(cleaned) == 0 {
		return result, nil
	}

	consumedItems, err := r.db.BuildItem.Query().
		Where(
			builditem.EntityIDIn(cleaned...),
			builditem.HasBuildWith(
				build.GroupID(gid),
				build.StockConsumed(true),
			),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	for _, bi := range consumedItems {
		result[bi.EntityID] += bi.Quantity
	}
	return result, nil
}

func mapBuildSummaryAndItems(b *ent.Build, usedMap map[uuid.UUID]int) (BuildSummary, []BuildItemOut) {
	itemsOut := make([]BuildItemOut, 0, len(b.Edges.BuildItems))

	var (
		totalQty       int
		totalCost      float64
		shortageCount  int
		buildableCount int
	)

	if len(b.Edges.BuildItems) > 0 {
		buildableCount = math.MaxInt
	}

	for _, bi := range b.Edges.BuildItems {
		var (
			itemName     string
			manufacturer string
			modelNumber  string
			available    float64
			unitPrice    float64
			imageID      *uuid.UUID
			thumbnailID  *uuid.UUID
		)
		if bi.Edges.Entity != nil {
			itemName = bi.Edges.Entity.Name
			manufacturer = bi.Edges.Entity.Manufacturer
			modelNumber = bi.Edges.Entity.ModelNumber
			available = bi.Edges.Entity.Quantity
			unitPrice = bi.Edges.Entity.PurchasePrice
			if a, ok := lo.Find(bi.Edges.Entity.Edges.Attachments, func(a *ent.Attachment) bool {
				return a.Primary && a.Type == attachment.TypePhoto
			}); ok {
				id := a.ID
				imageID = &id
				if a.Edges.Thumbnail != nil && a.Edges.Thumbnail.ID != uuid.Nil {
					tid := a.Edges.Thumbnail.ID
					thumbnailID = &tid
				}
			}
		}

		usedInBuilds := usedMap[bi.EntityID]
		totalStock := available + float64(usedInBuilds)

		req := float64(bi.Quantity)
		shortage := math.Max(0, req-available)
		if shortage > 0 {
			shortageCount++
		}

		possible := 0
		if bi.Quantity > 0 && available > 0 {
			possible = int(math.Floor(available / req))
		}
		if possible < buildableCount {
			buildableCount = possible
		}

		lineTotal := req * unitPrice
		totalQty += bi.Quantity
		totalCost += lineTotal

		itemsOut = append(itemsOut, BuildItemOut{
			ID:           bi.ID,
			ItemID:       bi.EntityID,
			ItemName:     itemName,
			Manufacturer: manufacturer,
			ModelNumber:  modelNumber,
			Quantity:     bi.Quantity,
			InStock:      available,
			Available:    available,
			UsedInBuilds: usedInBuilds,
			TotalStock:   totalStock,
			Shortage:     shortage,
			UnitPrice:    unitPrice,
			LineTotal:    lineTotal,
			Notes:        bi.Notes,
			ImageID:      imageID,
			ThumbnailID:  thumbnailID,
		})
	}

	hasImage := b.ImagePath != nil && *b.ImagePath != ""
	var imageUpdatedAt *time.Time
	if hasImage {
		t := b.UpdatedAt
		imageUpdatedAt = &t
	}

	summary := BuildSummary{
		ID:                b.ID,
		Name:              b.Name,
		Description:       b.Description,
		Status:            string(b.Status),
		StockConsumed:     b.StockConsumed,
		ConsumedAt:        b.ConsumedAt,
		ItemCount:         len(itemsOut),
		TotalPartQuantity: totalQty,
		TotalCost:         totalCost,
		HasShortage:       shortageCount > 0,
		ShortageCount:     shortageCount,
		BuildableCount:    buildableCount,
		HasImage:          hasImage,
		ImageUpdatedAt:    imageUpdatedAt,
		CreatedAt:         b.CreatedAt,
		UpdatedAt:         b.UpdatedAt,
	}

	return summary, itemsOut
}

func (r *BuildRepository) GetAll(ctx context.Context, gid uuid.UUID) ([]BuildSummary, error) {
	builds, err := r.db.Build.Query().
		Where(build.GroupID(gid)).
		WithBuildItems(func(q *ent.BuildItemQuery) {
			q.WithEntity()
		}).
		Order(ent.Desc(build.FieldUpdatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	var entityIDs []uuid.UUID
	for _, b := range builds {
		for _, bi := range b.Edges.BuildItems {
			entityIDs = append(entityIDs, bi.EntityID)
		}
	}
	usedMap, err := r.consumedQuantitiesByEntity(ctx, gid, entityIDs)
	if err != nil {
		return nil, err
	}

	return lo.Map(builds, func(b *ent.Build, _ int) BuildSummary {
		summary, _ := mapBuildSummaryAndItems(b, usedMap)
		return summary
	}), nil
}

func (r *BuildRepository) GetOne(ctx context.Context, gid, id uuid.UUID) (BuildOut, error) {
	b, err := r.db.Build.Query().
		Where(build.ID(id), build.GroupID(gid)).
		WithBuildItems(func(q *ent.BuildItemQuery) {
			q.WithEntity(func(eq *ent.EntityQuery) {
				eq.WithAttachments(func(aq *ent.AttachmentQuery) {
					aq.Where(attachment.Primary(true))
					aq.WithThumbnail()
				})
			}).Order(ent.Asc(builditem.FieldCreatedAt))
		}).
		Only(ctx)
	if err != nil {
		return BuildOut{}, err
	}

	entityIDs := make([]uuid.UUID, 0, len(b.Edges.BuildItems))
	for _, bi := range b.Edges.BuildItems {
		entityIDs = append(entityIDs, bi.EntityID)
	}
	usedMap, err := r.consumedQuantitiesByEntity(ctx, gid, entityIDs)
	if err != nil {
		return BuildOut{}, err
	}

	summary, items := mapBuildSummaryAndItems(b, usedMap)
	return BuildOut{
		BuildSummary: summary,
		Items:        items,
	}, nil
}

func (r *BuildRepository) Create(ctx context.Context, gid uuid.UUID, data BuildCreate) (BuildOut, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return BuildOut{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := validateBuildItemsInput(ctx, tx.Entity, gid, data.Items); err != nil {
		return BuildOut{}, err
	}

	status := build.StatusDraft
	if data.Status != "" {
		status = build.Status(data.Status)
	}

	b, err := tx.Build.Create().
		SetGroupID(gid).
		SetName(data.Name).
		SetDescription(data.Description).
		SetStatus(status).
		SetStockConsumed(false).
		Save(ctx)
	if err != nil {
		return BuildOut{}, err
	}

	for _, item := range data.Items {
		if _, err := tx.BuildItem.Create().
			SetBuildID(b.ID).
			SetEntityID(item.ItemID).
			SetQuantity(item.Quantity).
			SetNotes(item.Notes).
			Save(ctx); err != nil {
			return BuildOut{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return BuildOut{}, err
	}

	return r.GetOne(ctx, gid, b.ID)
}

func (r *BuildRepository) Update(ctx context.Context, gid uuid.UUID, data BuildUpdate) (BuildOut, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return BuildOut{}, err
	}
	defer func() { _ = tx.Rollback() }()

	b, err := tx.Build.Query().
		Where(build.ID(data.ID), build.GroupID(gid)).
		WithBuildItems().
		Only(ctx)
	if err != nil {
		return BuildOut{}, err
	}

	if b.StockConsumed {
		if data.Items != nil && !buildItemsEqual(b.Edges.BuildItems, *data.Items) {
			return BuildOut{}, validate.NewRequestError(
				errors.New("cannot modify BOM items while stock is consumed; release stock first"),
				http.StatusConflict,
			)
		}
		if data.Status != "" && data.Status != string(build.StatusBuilt) {
			return BuildOut{}, validate.NewRequestError(
				errors.New("cannot change build status while stock is consumed; release stock first"),
				http.StatusConflict,
			)
		}
	}

	upd := tx.Build.UpdateOneID(b.ID).
		SetName(data.Name).
		SetDescription(data.Description)

	if !b.StockConsumed && data.Status != "" {
		upd.SetStatus(build.Status(data.Status))
	}

	if _, err := upd.Save(ctx); err != nil {
		return BuildOut{}, err
	}

	if !b.StockConsumed && data.Items != nil {
		if err := validateBuildItemsInput(ctx, tx.Entity, gid, *data.Items); err != nil {
			return BuildOut{}, err
		}

		if _, err := tx.BuildItem.Delete().
			Where(builditem.BuildID(b.ID)).
			Exec(ctx); err != nil {
			return BuildOut{}, err
		}

		for _, item := range *data.Items {
			if _, err := tx.BuildItem.Create().
				SetBuildID(b.ID).
				SetEntityID(item.ItemID).
				SetQuantity(item.Quantity).
				SetNotes(item.Notes).
				Save(ctx); err != nil {
				return BuildOut{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return BuildOut{}, err
	}

	return r.GetOne(ctx, gid, b.ID)
}

func (r *BuildRepository) Delete(ctx context.Context, gid, id uuid.UUID, releaseStock bool) error {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	b, err := tx.Build.Query().
		Where(build.ID(id), build.GroupID(gid)).
		WithBuildItems().
		Only(ctx)
	if err != nil {
		return err
	}

	restored := false
	if releaseStock && b.StockConsumed {
		for _, bi := range b.Edges.BuildItems {
			if err := tx.Entity.UpdateOneID(bi.EntityID).
				AddQuantity(float64(bi.Quantity)).
				Exec(ctx); err != nil {
				return err
			}
		}
		restored = true
	}

	if err := tx.Build.DeleteOneID(b.ID).Exec(ctx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	if restored {
		r.publishMutationEvent(gid)
	}
	return nil
}

func (r *BuildRepository) Consume(ctx context.Context, gid, id uuid.UUID, force bool) (BuildOut, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return BuildOut{}, err
	}
	defer func() { _ = tx.Rollback() }()

	b, err := tx.Build.Query().
		Where(build.ID(id), build.GroupID(gid)).
		WithBuildItems(func(q *ent.BuildItemQuery) {
			q.WithEntity()
		}).
		Only(ctx)
	if err != nil {
		return BuildOut{}, err
	}

	if b.StockConsumed {
		return BuildOut{}, validate.NewRequestError(
			errors.New("build stock has already been consumed"),
			http.StatusConflict,
		)
	}

	if len(b.Edges.BuildItems) == 0 {
		return BuildOut{}, validate.NewRequestError(
			errors.New("cannot consume stock for a build with no BOM items"),
			http.StatusBadRequest,
		)
	}

	var shortages []string
	for _, bi := range b.Edges.BuildItems {
		if bi.Edges.Entity == nil {
			return BuildOut{}, &ent.NotFoundError{}
		}
		req := float64(bi.Quantity)
		if !force && bi.Edges.Entity.Quantity < req {
			shortages = append(shortages, fmt.Sprintf("%s (need %d, have %g)", bi.Edges.Entity.Name, bi.Quantity, bi.Edges.Entity.Quantity))
		}
	}
	if len(shortages) > 0 {
		sort.Strings(shortages)
		return BuildOut{}, validate.NewRequestError(
			fmt.Errorf("insufficient stock for: %s", strings.Join(shortages, "; ")),
			http.StatusConflict,
		)
	}

	for _, bi := range b.Edges.BuildItems {
		if err := tx.Entity.UpdateOneID(bi.EntityID).
			AddQuantity(-float64(bi.Quantity)).
			Exec(ctx); err != nil {
			return BuildOut{}, err
		}
	}

	now := time.Now()
	if err := tx.Build.UpdateOneID(b.ID).
		SetStatus(build.StatusBuilt).
		SetStockConsumed(true).
		SetConsumedAt(now).
		Exec(ctx); err != nil {
		return BuildOut{}, err
	}

	if err := tx.Commit(); err != nil {
		return BuildOut{}, err
	}

	r.publishMutationEvent(gid)
	return r.GetOne(ctx, gid, b.ID)
}

func (r *BuildRepository) Release(ctx context.Context, gid, id uuid.UUID) (BuildOut, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return BuildOut{}, err
	}
	defer func() { _ = tx.Rollback() }()

	b, err := tx.Build.Query().
		Where(build.ID(id), build.GroupID(gid)).
		WithBuildItems().
		Only(ctx)
	if err != nil {
		return BuildOut{}, err
	}

	if !b.StockConsumed {
		return BuildOut{}, validate.NewRequestError(
			errors.New("build stock has not been consumed"),
			http.StatusConflict,
		)
	}

	for _, bi := range b.Edges.BuildItems {
		if err := tx.Entity.UpdateOneID(bi.EntityID).
			AddQuantity(float64(bi.Quantity)).
			Exec(ctx); err != nil {
			return BuildOut{}, err
		}
	}

	if err := tx.Build.UpdateOneID(b.ID).
		SetStatus(build.StatusDisassembled).
		SetStockConsumed(false).
		Exec(ctx); err != nil {
		return BuildOut{}, err
	}

	if err := tx.Commit(); err != nil {
		return BuildOut{}, err
	}

	r.publishMutationEvent(gid)
	return r.GetOne(ctx, gid, b.ID)
}

func (r *BuildRepository) GetBuildsByItemID(ctx context.Context, gid, itemID uuid.UUID) (ItemBuildsResponse, error) {
	if itemID == uuid.Nil {
		return ItemBuildsResponse{}, &ent.NotFoundError{}
	}
	entItem, err := r.db.Entity.Query().
		Where(entity.ID(itemID), entity.HasGroupWith(group.ID(gid))).
		Only(ctx)
	if err != nil {
		return ItemBuildsResponse{}, err
	}

	items, err := r.db.BuildItem.Query().
		Where(
			builditem.EntityID(itemID),
			builditem.HasBuildWith(build.GroupID(gid)),
		).
		WithBuild().
		All(ctx)
	if err != nil {
		return ItemBuildsResponse{}, err
	}

	usages := make([]ItemBuildUsage, 0, len(items))
	totalQty := 0
	consumedQty := 0
	for _, bi := range items {
		if bi.Edges.Build == nil {
			continue
		}
		totalQty += bi.Quantity
		if bi.Edges.Build.StockConsumed {
			consumedQty += bi.Quantity
		}
		usages = append(usages, ItemBuildUsage{
			BuildID:       bi.BuildID,
			BuildName:     bi.Edges.Build.Name,
			Status:        string(bi.Edges.Build.Status),
			StockConsumed: bi.Edges.Build.StockConsumed,
			Quantity:      bi.Quantity,
			Notes:         bi.Notes,
			UpdatedAt:     bi.Edges.Build.UpdatedAt,
		})
	}

	sort.Slice(usages, func(i, j int) bool {
		if !usages[i].UpdatedAt.Equal(usages[j].UpdatedAt) {
			return usages[i].UpdatedAt.After(usages[j].UpdatedAt)
		}
		return usages[i].BuildName < usages[j].BuildName
	})

	return ItemBuildsResponse{
		ItemID:            itemID,
		BuildCount:        len(usages),
		TotalQuantity:     totalQty,
		ConsumedQuantity:  consumedQty,
		AvailableQuantity: entItem.Quantity,
		TotalStock:        entItem.Quantity + float64(consumedQty),
		Builds:            usages,
	}, nil
}

func (r *BuildRepository) GetImageInfo(ctx context.Context, gid, buildID uuid.UUID) (string, string, error) {
	b, err := r.db.Build.Query().
		Where(build.ID(buildID), build.GroupID(gid)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", "", validate.NewRequestError(err, http.StatusNotFound)
		}
		return "", "", err
	}
	if b.ImagePath == nil || *b.ImagePath == "" {
		return "", "", validate.NewRequestError(errors.New("build image not found"), http.StatusNotFound)
	}
	mimeType := "application/octet-stream"
	if b.ImageMime != nil && *b.ImageMime != "" {
		mimeType = *b.ImageMime
	}
	return *b.ImagePath, mimeType, nil
}

func (r *BuildRepository) SetImageInfo(ctx context.Context, gid, buildID uuid.UUID, path, mimeType string) (string, BuildOut, error) {
	b, err := r.db.Build.Query().
		Where(build.ID(buildID), build.GroupID(gid)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", BuildOut{}, validate.NewRequestError(err, http.StatusNotFound)
		}
		return "", BuildOut{}, err
	}

	oldPath := ""
	if b.ImagePath != nil {
		oldPath = *b.ImagePath
	}

	if err := r.db.Build.UpdateOneID(b.ID).
		SetImagePath(path).
		SetImageMime(mimeType).
		Exec(ctx); err != nil {
		return "", BuildOut{}, err
	}

	out, err := r.GetOne(ctx, gid, buildID)
	if err != nil {
		return "", BuildOut{}, err
	}
	return oldPath, out, nil
}

func (r *BuildRepository) ClearImageInfo(ctx context.Context, gid, buildID uuid.UUID) (string, BuildOut, error) {
	b, err := r.db.Build.Query().
		Where(build.ID(buildID), build.GroupID(gid)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", BuildOut{}, validate.NewRequestError(err, http.StatusNotFound)
		}
		return "", BuildOut{}, err
	}

	oldPath := ""
	if b.ImagePath != nil {
		oldPath = *b.ImagePath
	}

	if err := r.db.Build.UpdateOneID(b.ID).
		ClearImagePath().
		ClearImageMime().
		Exec(ctx); err != nil {
		return "", BuildOut{}, err
	}

	out, err := r.GetOne(ctx, gid, buildID)
	if err != nil {
		return "", BuildOut{}, err
	}
	return oldPath, out, nil
}
