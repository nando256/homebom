package repo

import (
	"context"
	"errors"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services/reporting/eventbus"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/build"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/builditem"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/entity"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/group"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/purchaseentry"
	"github.com/sysadminsmedia/homebox/backend/internal/data/types"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
)

type PurchaseEntryRepository struct {
	db  *ent.Client
	bus *eventbus.EventBus
}

type (
	PurchaseEntryCreate struct {
		Quantity     float64    `json:"quantity"     validate:"required,gt=0"`
		UnitPrice    float64    `json:"unitPrice"    validate:"gte=0"`
		PurchaseDate types.Date `json:"purchaseDate"`
		PurchaseFrom string     `json:"purchaseFrom" validate:"max=255"`
		Notes        string     `json:"notes"        validate:"max=1000"`
		SKU          string     `json:"sku"          validate:"max=255"`
		OrderNumber  string     `json:"orderNumber"  validate:"max=255"`
		PurchaseURL  string     `json:"purchaseUrl"  validate:"max=2048"`
		AddToStock   *bool      `json:"addToStock"`
		SeedExisting bool       `json:"seedExisting"`
	}

	PurchaseEntryUpdate struct {
		ID           uuid.UUID  `json:"-"`
		Quantity     float64    `json:"quantity"     validate:"required,gt=0"`
		UnitPrice    float64    `json:"unitPrice"    validate:"gte=0"`
		PurchaseDate types.Date `json:"purchaseDate"`
		PurchaseFrom string     `json:"purchaseFrom" validate:"max=255"`
		Notes        string     `json:"notes"        validate:"max=1000"`
		SKU          string     `json:"sku"          validate:"max=255"`
		OrderNumber  string     `json:"orderNumber"  validate:"max=255"`
		PurchaseURL  string     `json:"purchaseUrl"  validate:"max=2048"`
		AdjustStock  *bool      `json:"adjustStock"`
	}

	PurchaseEntryOut struct {
		ID           uuid.UUID  `json:"id"`
		ItemID       uuid.UUID  `json:"itemId"`
		Quantity     float64    `json:"quantity"`
		UnitPrice    float64    `json:"unitPrice"`
		TotalPrice   float64    `json:"totalPrice"`
		PurchaseDate *time.Time `json:"purchaseDate,omitempty"`
		PurchaseFrom string     `json:"purchaseFrom"`
		Notes        string     `json:"notes"`
		SKU          string     `json:"sku"`
		OrderNumber  string     `json:"orderNumber"`
		PurchaseURL  string     `json:"purchaseUrl"`
		CreatedAt    time.Time  `json:"createdAt"`
		UpdatedAt    time.Time  `json:"updatedAt"`
	}

	PurchaseEntriesResponse struct {
		ItemID           uuid.UUID          `json:"itemId"`
		PurchaseCount    int                `json:"purchaseCount"`
		TotalQuantity    float64            `json:"totalQuantity"`
		TotalSpent       float64            `json:"totalSpent"`
		AverageUnitPrice float64            `json:"averageUnitPrice"`
		Entries          []PurchaseEntryOut `json:"entries"`
	}
)

func (r *PurchaseEntryRepository) publishMutationEvent(gid uuid.UUID) {
	if r.bus != nil {
		r.bus.Publish(eventbus.EventEntityMutation, eventbus.GroupMutationEvent{GID: gid})
	}
}

func mapPurchaseEntryOut(pe *ent.PurchaseEntry) PurchaseEntryOut {
	return PurchaseEntryOut{
		ID:           pe.ID,
		ItemID:       pe.EntityID,
		Quantity:     pe.Quantity,
		UnitPrice:    pe.UnitPrice,
		TotalPrice:   pe.Quantity * pe.UnitPrice,
		PurchaseDate: pe.PurchaseDate,
		PurchaseFrom: pe.PurchaseFrom,
		Notes:        pe.Notes,
		SKU:          pe.Sku,
		OrderNumber:  pe.OrderNumber,
		PurchaseURL:  pe.PurchaseURL,
		CreatedAt:    pe.CreatedAt,
		UpdatedAt:    pe.UpdatedAt,
	}
}

func buildPurchaseEntriesResponse(itemID uuid.UUID, entries []*ent.PurchaseEntry) PurchaseEntriesResponse {
	out := make([]PurchaseEntryOut, 0, len(entries))
	var totalQty, totalSpent float64
	for _, pe := range entries {
		mapped := mapPurchaseEntryOut(pe)
		out = append(out, mapped)
		totalQty += pe.Quantity
		totalSpent += mapped.TotalPrice
	}

	sort.Slice(out, func(i, j int) bool {
		hasDateI := out[i].PurchaseDate != nil && !out[i].PurchaseDate.IsZero()
		hasDateJ := out[j].PurchaseDate != nil && !out[j].PurchaseDate.IsZero()
		if hasDateI != hasDateJ {
			return hasDateI
		}
		if hasDateI && hasDateJ {
			di := out[i].PurchaseDate.UTC().Format("2006-01-02")
			dj := out[j].PurchaseDate.UTC().Format("2006-01-02")
			if di != dj {
				return di > dj
			}
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})

	avgPrice := 0.0
	if totalQty > 0 {
		avgPrice = math.Round((totalSpent/totalQty)*100) / 100
	}

	return PurchaseEntriesResponse{
		ItemID:           itemID,
		PurchaseCount:    len(out),
		TotalQuantity:    totalQty,
		TotalSpent:       totalSpent,
		AverageUnitPrice: avgPrice,
		Entries:          out,
	}
}

func syncEntityPurchaseSummary(ctx context.Context, tx *ent.Tx, itemID uuid.UUID) error {
	entries, err := tx.PurchaseEntry.Query().
		Where(purchaseentry.EntityID(itemID)).
		All(ctx)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return nil
	}

	resp := buildPurchaseEntriesResponse(itemID, entries)
	upd := tx.Entity.UpdateOneID(itemID).
		SetPurchasePrice(resp.AverageUnitPrice)

	// Update latest purchase_from and purchase_date from the most recent entry
	for _, e := range resp.Entries {
		if e.PurchaseFrom != "" {
			upd.SetPurchaseFrom(e.PurchaseFrom)
			break
		}
	}
	for _, e := range resp.Entries {
		if e.PurchaseDate != nil && !e.PurchaseDate.IsZero() {
			upd.SetPurchaseDate(*e.PurchaseDate)
			break
		}
	}

	return upd.Exec(ctx)
}

func (r *PurchaseEntryRepository) GetByItemID(ctx context.Context, gid, itemID uuid.UUID) (PurchaseEntriesResponse, error) {
	if itemID == uuid.Nil {
		return PurchaseEntriesResponse{}, &ent.NotFoundError{}
	}
	if err := assertEntityInGroup(ctx, r.db.Entity, gid, itemID); err != nil {
		return PurchaseEntriesResponse{}, err
	}

	entries, err := r.db.PurchaseEntry.Query().
		Where(purchaseentry.EntityID(itemID)).
		All(ctx)
	if err != nil {
		return PurchaseEntriesResponse{}, err
	}

	return buildPurchaseEntriesResponse(itemID, entries), nil
}

func (r *PurchaseEntryRepository) Create(ctx context.Context, gid, itemID uuid.UUID, data PurchaseEntryCreate) (PurchaseEntriesResponse, error) {
	if itemID == uuid.Nil {
		return PurchaseEntriesResponse{}, &ent.NotFoundError{}
	}
	if data.Quantity <= 0 {
		return PurchaseEntriesResponse{}, validate.NewRequestError(errors.New("quantity must be greater than 0"), http.StatusBadRequest)
	}
	if data.UnitPrice < 0 {
		return PurchaseEntriesResponse{}, validate.NewRequestError(errors.New("unitPrice cannot be negative"), http.StatusBadRequest)
	}

	tx, err := r.db.Tx(ctx)
	if err != nil {
		return PurchaseEntriesResponse{}, err
	}
	defer func() { _ = tx.Rollback() }()

	entItem, err := tx.Entity.Query().
		Where(entity.ID(itemID), entity.HasGroupWith(group.ID(gid))).
		Only(ctx)
	if err != nil {
		return PurchaseEntriesResponse{}, err
	}

	sku := strings.TrimSpace(data.SKU)
	orderNumber := strings.TrimSpace(data.OrderNumber)
	purchaseURL := strings.TrimSpace(data.PurchaseURL)

	// Prevent duplicate registration for the same orderNumber (and sku when specified)
	if orderNumber != "" {
		dupQ := tx.PurchaseEntry.Query().
			Where(
				purchaseentry.EntityID(itemID),
				purchaseentry.OrderNumber(orderNumber),
			)
		if sku != "" {
			dupQ = dupQ.Where(purchaseentry.Sku(sku))
		}
		exists, err := dupQ.Exist(ctx)
		if err != nil {
			return PurchaseEntriesResponse{}, err
		}
		if exists {
			return PurchaseEntriesResponse{}, validate.NewRequestError(
				errors.New("purchase entry with this orderNumber already exists"),
				http.StatusConflict,
			)
		}
	}

	// Optionally preserve existing item purchase details as the initial purchase entry
	if data.SeedExisting {
		existingCount, err := tx.PurchaseEntry.Query().
			Where(purchaseentry.EntityID(itemID)).
			Count(ctx)
		if err != nil {
			return PurchaseEntriesResponse{}, err
		}
		if existingCount == 0 && (entItem.PurchasePrice > 0 || entItem.PurchaseFrom != "" || !entItem.PurchaseDate.IsZero()) {
			consumedItems, err := tx.BuildItem.Query().
				Where(
					builditem.EntityID(itemID),
					builditem.HasBuildWith(build.GroupID(gid), build.StockConsumed(true)),
				).
				All(ctx)
			if err != nil {
				return PurchaseEntriesResponse{}, err
			}
			var consumedQty float64
			for _, bi := range consumedItems {
				consumedQty += float64(bi.Quantity)
			}
			initialQty := entItem.Quantity + consumedQty
			if initialQty > 0 {
				seedQ := tx.PurchaseEntry.Create().
					SetEntityID(itemID).
					SetQuantity(initialQty).
					SetUnitPrice(entItem.PurchasePrice).
					SetPurchaseFrom(entItem.PurchaseFrom)
				if !entItem.PurchaseDate.IsZero() {
					seedQ.SetPurchaseDate(entItem.PurchaseDate)
				}
				if _, err := seedQ.Save(ctx); err != nil {
					return PurchaseEntriesResponse{}, err
				}
			}
		}
	}

	createQ := tx.PurchaseEntry.Create().
		SetEntityID(itemID).
		SetQuantity(data.Quantity).
		SetUnitPrice(data.UnitPrice).
		SetPurchaseFrom(data.PurchaseFrom).
		SetNotes(data.Notes).
		SetSku(sku).
		SetOrderNumber(orderNumber).
		SetPurchaseURL(purchaseURL)

	if !data.PurchaseDate.Time().IsZero() {
		createQ.SetPurchaseDate(data.PurchaseDate.Time())
	}

	if _, err := createQ.Save(ctx); err != nil {
		return PurchaseEntriesResponse{}, err
	}

	addToStock := true
	if data.AddToStock != nil {
		addToStock = *data.AddToStock
	}
	if addToStock {
		if err := tx.Entity.UpdateOneID(itemID).
			AddQuantity(data.Quantity).
			Exec(ctx); err != nil {
			return PurchaseEntriesResponse{}, err
		}
	}

	if err := syncEntityPurchaseSummary(ctx, tx, itemID); err != nil {
		return PurchaseEntriesResponse{}, err
	}

	if err := tx.Commit(); err != nil {
		return PurchaseEntriesResponse{}, err
	}

	r.publishMutationEvent(gid)
	return r.GetByItemID(ctx, gid, itemID)
}

func (r *PurchaseEntryRepository) Update(ctx context.Context, gid uuid.UUID, data PurchaseEntryUpdate) (PurchaseEntriesResponse, error) {
	if data.Quantity <= 0 {
		return PurchaseEntriesResponse{}, validate.NewRequestError(errors.New("quantity must be greater than 0"), http.StatusBadRequest)
	}
	if data.UnitPrice < 0 {
		return PurchaseEntriesResponse{}, validate.NewRequestError(errors.New("unitPrice cannot be negative"), http.StatusBadRequest)
	}

	tx, err := r.db.Tx(ctx)
	if err != nil {
		return PurchaseEntriesResponse{}, err
	}
	defer func() { _ = tx.Rollback() }()

	pe, err := tx.PurchaseEntry.Query().
		Where(
			purchaseentry.ID(data.ID),
			purchaseentry.HasEntityWith(entity.HasGroupWith(group.ID(gid))),
		).
		Only(ctx)
	if err != nil {
		return PurchaseEntriesResponse{}, err
	}

	sku := strings.TrimSpace(data.SKU)
	orderNumber := strings.TrimSpace(data.OrderNumber)
	purchaseURL := strings.TrimSpace(data.PurchaseURL)

	if orderNumber != "" {
		dupQ := tx.PurchaseEntry.Query().
			Where(
				purchaseentry.IDNEQ(pe.ID),
				purchaseentry.EntityID(pe.EntityID),
				purchaseentry.OrderNumber(orderNumber),
			)
		if sku != "" {
			dupQ = dupQ.Where(purchaseentry.Sku(sku))
		}
		exists, err := dupQ.Exist(ctx)
		if err != nil {
			return PurchaseEntriesResponse{}, err
		}
		if exists {
			return PurchaseEntriesResponse{}, validate.NewRequestError(
				errors.New("purchase entry with this orderNumber already exists"),
				http.StatusConflict,
			)
		}
	}

	delta := data.Quantity - pe.Quantity

	upd := tx.PurchaseEntry.UpdateOneID(pe.ID).
		SetQuantity(data.Quantity).
		SetUnitPrice(data.UnitPrice).
		SetPurchaseFrom(data.PurchaseFrom).
		SetNotes(data.Notes).
		SetSku(sku).
		SetOrderNumber(orderNumber).
		SetPurchaseURL(purchaseURL)

	if !data.PurchaseDate.Time().IsZero() {
		upd.SetPurchaseDate(data.PurchaseDate.Time())
	} else {
		upd.ClearPurchaseDate()
	}

	if _, err := upd.Save(ctx); err != nil {
		return PurchaseEntriesResponse{}, err
	}

	adjustStock := true
	if data.AdjustStock != nil {
		adjustStock = *data.AdjustStock
	}
	if adjustStock && delta != 0 {
		if err := tx.Entity.UpdateOneID(pe.EntityID).
			AddQuantity(delta).
			Exec(ctx); err != nil {
			return PurchaseEntriesResponse{}, err
		}
	}

	if err := syncEntityPurchaseSummary(ctx, tx, pe.EntityID); err != nil {
		return PurchaseEntriesResponse{}, err
	}

	if err := tx.Commit(); err != nil {
		return PurchaseEntriesResponse{}, err
	}

	r.publishMutationEvent(gid)
	return r.GetByItemID(ctx, gid, pe.EntityID)
}

func (r *PurchaseEntryRepository) Delete(ctx context.Context, gid, entryID uuid.UUID, adjustStock bool) error {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	pe, err := tx.PurchaseEntry.Query().
		Where(
			purchaseentry.ID(entryID),
			purchaseentry.HasEntityWith(entity.HasGroupWith(group.ID(gid))),
		).
		Only(ctx)
	if err != nil {
		return err
	}

	itemID := pe.EntityID
	qty := pe.Quantity

	if err := tx.PurchaseEntry.DeleteOneID(pe.ID).Exec(ctx); err != nil {
		return err
	}

	if adjustStock {
		if err := tx.Entity.UpdateOneID(itemID).
			AddQuantity(-qty).
			Exec(ctx); err != nil {
			return err
		}
	}

	if err := syncEntityPurchaseSummary(ctx, tx, itemID); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	r.publishMutationEvent(gid)
	return nil
}
