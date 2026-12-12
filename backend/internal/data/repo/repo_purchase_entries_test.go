package repo

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/data/types"
)

func TestPurchaseEntryRepository_MultiPurchaseAndWeightedAverage(t *testing.T) {
	ctx := context.Background()

	// Create an item with initial stock=2, price=80, purchaseFrom="Vendor A"
	et, err := tRepos.EntityTypes.GetDefault(ctx, tGroup.ID, false)
	require.NoError(t, err)

	created, err := tRepos.Entities.Create(ctx, tGroup.ID, EntityCreate{
		Name:         "Raspberry Pi 5",
		Quantity:     2,
		EntityTypeID: et.ID,
	})
	require.NoError(t, err)

	d1 := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	_, err = tRepos.Entities.UpdateByGroup(ctx, tGroup.ID, EntityUpdate{
		ID:            created.ID,
		Name:          "Raspberry Pi 5",
		Quantity:      2,
		PurchasePrice: 80.0,
		PurchaseFrom:  "Vendor A",
		PurchaseDate:  types.DateFromTime(d1),
		EntityTypeID:  et.ID,
	})
	require.NoError(t, err)

	// Add a second purchase with SeedExisting=true: qty=3, unitPrice=90, Vendor B
	d2 := time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)
	resp, err := tRepos.PurchaseEntries.Create(ctx, tGroup.ID, created.ID, PurchaseEntryCreate{
		Quantity:     3,
		UnitPrice:    90.0,
		PurchaseDate: types.DateFromTime(d2),
		PurchaseFrom: "Vendor B",
		Notes:        "Second batch",
		SeedExisting: true,
	})
	require.NoError(t, err)

	assert.Equal(t, 2, resp.PurchaseCount)
	assert.InDelta(t, 5.0, resp.TotalQuantity, 1e-9)
	assert.InDelta(t, 430.0, resp.TotalSpent, 1e-9)
	assert.InDelta(t, 86.0, resp.AverageUnitPrice, 1e-9)

	// Verify entity stock incremented to 5, weighted avg price=86, latest vendor=Vendor B
	itemAfter, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, created.ID)
	require.NoError(t, err)
	assert.InDelta(t, 5.0, itemAfter.Quantity, 1e-9)
	assert.InDelta(t, 86.0, itemAfter.PurchasePrice, 1e-9)
	assert.Equal(t, "Vendor B", itemAfter.PurchaseFrom)

	// Update the second purchase entry from qty=3 to qty=2 (adjusts stock -1 -> 4, avg=(160+180)/4=85)
	secondEntryID := resp.Entries[0].ID
	if resp.Entries[0].PurchaseFrom != "Vendor B" {
		secondEntryID = resp.Entries[1].ID
	}
	updated, err := tRepos.PurchaseEntries.Update(ctx, tGroup.ID, PurchaseEntryUpdate{
		ID:           secondEntryID,
		Quantity:     2,
		UnitPrice:    90.0,
		PurchaseDate: types.DateFromTime(d2),
		PurchaseFrom: "Vendor B",
		Notes:        "Corrected qty",
	})
	require.NoError(t, err)
	assert.InDelta(t, 4.0, updated.TotalQuantity, 1e-9)
	assert.InDelta(t, 85.0, updated.AverageUnitPrice, 1e-9)

	itemAfterUpdate, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, created.ID)
	require.NoError(t, err)
	assert.InDelta(t, 4.0, itemAfterUpdate.Quantity, 1e-9)
	assert.InDelta(t, 85.0, itemAfterUpdate.PurchasePrice, 1e-9)

	// Delete the second entry with adjustStock=true -> stock=2, avg=80
	require.NoError(t, tRepos.PurchaseEntries.Delete(ctx, tGroup.ID, secondEntryID, true))
	itemAfterDelete, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, created.ID)
	require.NoError(t, err)
	assert.InDelta(t, 2.0, itemAfterDelete.Quantity, 1e-9)
	assert.InDelta(t, 80.0, itemAfterDelete.PurchasePrice, 1e-9)

	// Cross-tenant isolation
	otherGroup, err := tRepos.Groups.GroupCreate(ctx, "other-purchase-group", uuid.Nil)
	require.NoError(t, err)
	_, err = tRepos.PurchaseEntries.GetByItemID(ctx, otherGroup.ID, created.ID)
	require.Error(t, err)
	assert.True(t, ent.IsNotFound(err))
}
