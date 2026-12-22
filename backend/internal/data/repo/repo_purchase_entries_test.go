package repo

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/data/types"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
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

func TestPurchaseEntryRepository_SKUOrderNumberURLAndDuplicateGuard(t *testing.T) {
	ctx := context.Background()

	et, err := tRepos.EntityTypes.GetDefault(ctx, tGroup.ID, false)
	require.NoError(t, err)

	item, err := tRepos.Entities.Create(ctx, tGroup.ID, EntityCreate{
		Name:         "ESP32-C3 SuperMini",
		Quantity:     0,
		EntityTypeID: et.ID,
	})
	require.NoError(t, err)

	orderNo := "1119182726540095"
	orderURL := "https://www.aliexpress.com/p/order/detail.html?orderId=1119182726540095"

	resp, err := tRepos.PurchaseEntries.Create(ctx, tGroup.ID, item.ID, PurchaseEntryCreate{
		Quantity:     5,
		UnitPrice:    2.5,
		PurchaseFrom: "AliExpress",
		SKU:          "ESP32-C3 5PCS",
		OrderNumber:  orderNo,
		PurchaseURL:  orderURL,
		Notes:        "Initial n8n import",
	})
	require.NoError(t, err)
	require.Len(t, resp.Entries, 1)
	assert.Equal(t, "ESP32-C3 5PCS", resp.Entries[0].SKU)
	assert.Equal(t, orderNo, resp.Entries[0].OrderNumber)
	assert.Equal(t, orderURL, resp.Entries[0].PurchaseURL)

	// Duplicate orderNumber + same SKU must return 409 Conflict and not increment stock
	_, err = tRepos.PurchaseEntries.Create(ctx, tGroup.ID, item.ID, PurchaseEntryCreate{
		Quantity:     5,
		UnitPrice:    2.5,
		PurchaseFrom: "AliExpress",
		SKU:          "ESP32-C3 5PCS",
		OrderNumber:  orderNo,
		PurchaseURL:  orderURL,
	})
	require.Error(t, err)
	var reqErr *validate.RequestError
	require.ErrorAs(t, err, &reqErr)
	assert.Equal(t, http.StatusConflict, reqErr.Status)

	itemAfterDup, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, item.ID)
	require.NoError(t, err)
	assert.InDelta(t, 5.0, itemAfterDup.Quantity, 1e-9)

	// Same orderNumber but different SKU is allowed (e.g. multiple variations in one order)
	resp2, err := tRepos.PurchaseEntries.Create(ctx, tGroup.ID, item.ID, PurchaseEntryCreate{
		Quantity:     2,
		UnitPrice:    3.0,
		PurchaseFrom: "AliExpress",
		SKU:          "Red, 0.2m",
		OrderNumber:  orderNo,
		PurchaseURL:  orderURL,
	})
	require.NoError(t, err)
	assert.Equal(t, 2, resp2.PurchaseCount)

	// Duplicate orderNumber without SKU also rejected when orderNumber already exists
	_, err = tRepos.PurchaseEntries.Create(ctx, tGroup.ID, item.ID, PurchaseEntryCreate{
		Quantity:     1,
		UnitPrice:    3.0,
		PurchaseFrom: "AliExpress",
		OrderNumber:  orderNo,
	})
	require.Error(t, err)
	require.ErrorAs(t, err, &reqErr)
	assert.Equal(t, http.StatusConflict, reqErr.Status)

	// Update fields
	updated, err := tRepos.PurchaseEntries.Update(ctx, tGroup.ID, PurchaseEntryUpdate{
		ID:           resp.Entries[0].ID,
		Quantity:     5,
		UnitPrice:    2.5,
		PurchaseFrom: "AliExpress",
		SKU:          "ESP32-C3 5PCS v2",
		OrderNumber:  orderNo,
		PurchaseURL:  orderURL,
	})
	require.NoError(t, err)
	foundUpdated := false
	for _, e := range updated.Entries {
		if e.ID == resp.Entries[0].ID {
			foundUpdated = true
			assert.Equal(t, "ESP32-C3 5PCS v2", e.SKU)
		}
	}
	assert.True(t, foundUpdated)
}

func TestEntityRepository_OrderByPurchaseDateAndOrderNumber(t *testing.T) {
	ctx := context.Background()

	grp, err := tRepos.Groups.GroupCreate(ctx, "sort-test-group", uuid.Nil)
	require.NoError(t, err)

	et, err := tRepos.EntityTypes.GetDefault(ctx, grp.ID, false)
	require.NoError(t, err)

	createItem := func(name string, pDate *time.Time, orderNo string) EntityOut {
		e, err := tRepos.Entities.Create(ctx, grp.ID, EntityCreate{
			Name:         name,
			Quantity:     1,
			EntityTypeID: et.ID,
		})
		require.NoError(t, err)

		if pDate != nil {
			e, err = tRepos.Entities.UpdateByGroup(ctx, grp.ID, EntityUpdate{
				ID:           e.ID,
				Name:         name,
				Quantity:     1,
				PurchaseDate: types.DateFromTime(*pDate),
				EntityTypeID: et.ID,
			})
			require.NoError(t, err)
		}

		if orderNo != "" {
			_, err = tRepos.PurchaseEntries.Create(ctx, grp.ID, e.ID, PurchaseEntryCreate{
				Quantity:    1,
				UnitPrice:   10,
				OrderNumber: orderNo,
			})
			require.NoError(t, err)
		}
		return e
	}

	dOld := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	dNew := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)

	createItem("Item-Old", &dOld, "ORD-200")
	createItem("Item-New", &dNew, "ORD-100")
	createItem("Item-NoMeta", nil, "")

	// purchaseDate DESC -> Item-New, Item-Old, Item-NoMeta (NULLS LAST)
	resDesc, err := tRepos.Entities.QueryByGroup(ctx, grp.ID, EntityQuery{
		OrderBy:        "purchaseDate",
		OrderDirection: "desc",
		Page:           1,
		PageSize:       10,
	})
	require.NoError(t, err)
	require.Len(t, resDesc.Items, 3)
	assert.Equal(t, "Item-New", resDesc.Items[0].Name)
	assert.Equal(t, "Item-Old", resDesc.Items[1].Name)
	assert.Equal(t, "Item-NoMeta", resDesc.Items[2].Name)

	// purchaseDate ASC -> Item-Old, Item-New, Item-NoMeta (NULLS LAST)
	resAsc, err := tRepos.Entities.QueryByGroup(ctx, grp.ID, EntityQuery{
		OrderBy:        "purchaseDate",
		OrderDirection: "asc",
		Page:           1,
		PageSize:       10,
	})
	require.NoError(t, err)
	require.Len(t, resAsc.Items, 3)
	assert.Equal(t, "Item-Old", resAsc.Items[0].Name)
	assert.Equal(t, "Item-New", resAsc.Items[1].Name)
	assert.Equal(t, "Item-NoMeta", resAsc.Items[2].Name)

	// orderNumber ASC -> ORD-100 (Item-New), ORD-200 (Item-Old), Item-NoMeta (NULLS LAST)
	resOrderAsc, err := tRepos.Entities.QueryByGroup(ctx, grp.ID, EntityQuery{
		OrderBy:        "orderNumber",
		OrderDirection: "asc",
		Page:           1,
		PageSize:       10,
	})
	require.NoError(t, err)
	require.Len(t, resOrderAsc.Items, 3)
	assert.Equal(t, "Item-New", resOrderAsc.Items[0].Name)
	assert.Equal(t, "Item-Old", resOrderAsc.Items[1].Name)
	assert.Equal(t, "Item-NoMeta", resOrderAsc.Items[2].Name)

	// orderNumber DESC -> ORD-200 (Item-Old), ORD-100 (Item-New), Item-NoMeta (NULLS LAST)
	resOrderDesc, err := tRepos.Entities.QueryByGroup(ctx, grp.ID, EntityQuery{
		OrderBy:        "orderNumber",
		OrderDirection: "desc",
		Page:           1,
		PageSize:       10,
	})
	require.NoError(t, err)
	require.Len(t, resOrderDesc.Items, 3)
	assert.Equal(t, "Item-Old", resOrderDesc.Items[0].Name)
	assert.Equal(t, "Item-New", resOrderDesc.Items[1].Name)
	assert.Equal(t, "Item-NoMeta", resOrderDesc.Items[2].Name)

	// Search by orderNumber (case-insensitive substring)
	resSearchExact, err := tRepos.Entities.QueryByGroup(ctx, grp.ID, EntityQuery{
		Search:   "ORD-200",
		Page:     1,
		PageSize: 10,
	})
	require.NoError(t, err)
	require.Len(t, resSearchExact.Items, 1)
	assert.Equal(t, "Item-Old", resSearchExact.Items[0].Name)

	resSearchLower, err := tRepos.Entities.QueryByGroup(ctx, grp.ID, EntityQuery{
		Search:   "ord-100",
		Page:     1,
		PageSize: 10,
	})
	require.NoError(t, err)
	require.Len(t, resSearchLower.Items, 1)
	assert.Equal(t, "Item-New", resSearchLower.Items[0].Name)
}

func TestEntityRepository_PurchaseDateRangeAndSummary(t *testing.T) {
	ctx := context.Background()

	grp, err := tRepos.Groups.GroupCreate(ctx, "date-range-test-group", uuid.Nil)
	require.NoError(t, err)

	et, err := tRepos.EntityTypes.GetDefault(ctx, grp.ID, false)
	require.NoError(t, err)

	// Item A: bought 2 units @ 100 on 2025-11-15, and 3 units @ 200 on 2026-06-10
	// Weighted avg unit price = (200 + 600) / 5 = 160
	itemA, err := tRepos.Entities.Create(ctx, grp.ID, EntityCreate{
		Name:         "Part-A",
		Quantity:     0,
		EntityTypeID: et.ID,
	})
	require.NoError(t, err)

	d2025 := time.Date(2025, 11, 15, 0, 0, 0, 0, time.UTC)
	d2026 := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)
	_, err = tRepos.PurchaseEntries.Create(ctx, grp.ID, itemA.ID, PurchaseEntryCreate{
		Quantity:     2,
		UnitPrice:    100,
		PurchaseDate: types.DateFromTime(d2025),
	})
	require.NoError(t, err)
	_, err = tRepos.PurchaseEntries.Create(ctx, grp.ID, itemA.ID, PurchaseEntryCreate{
		Quantity:     3,
		UnitPrice:    200,
		PurchaseDate: types.DateFromTime(d2026),
	})
	require.NoError(t, err)

	// Item B: bought 1 unit @ 50 on 2025-05-01 (outside 2026 range)
	itemB, err := tRepos.Entities.Create(ctx, grp.ID, EntityCreate{
		Name:         "Part-B",
		Quantity:     0,
		EntityTypeID: et.ID,
	})
	require.NoError(t, err)
	d2025May := time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC)
	_, err = tRepos.PurchaseEntries.Create(ctx, grp.ID, itemB.ID, PurchaseEntryCreate{
		Quantity:     1,
		UnitPrice:    50,
		PurchaseDate: types.DateFromTime(d2025May),
	})
	require.NoError(t, err)

	// Consume 1 unit of Part-A in a build -> stock=4 (value 4*160=640), built=1 (value 1*160=160)
	b, err := tRepos.Builds.Create(ctx, grp.ID, BuildCreate{
		Name:   "Build-Range-Test",
		Status: "draft",
		Items:  []BuildItemInput{{ItemID: itemA.ID, Quantity: 1}},
	})
	require.NoError(t, err)
	_, err = tRepos.Builds.Consume(ctx, grp.ID, b.ID, false)
	require.NoError(t, err)

	q2026 := EntityQuery{
		PurchaseDateFrom: "2026-01-01",
		PurchaseDateTo:   "2026-12-31",
		Page:             1,
		PageSize:         10,
	}

	res, err := tRepos.Entities.QueryByGroup(ctx, grp.ID, q2026)
	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	assert.Equal(t, "Part-A", res.Items[0].Name)
	assert.InDelta(t, 600.0, res.Items[0].TotalSpent, 0.01)

	summary, err := tRepos.Entities.SummarizeQueryByGroup(ctx, grp.ID, q2026)
	require.NoError(t, err)
	assert.InDelta(t, 600.0, summary.TotalSpent, 0.01)
	assert.InDelta(t, 640.0, summary.StockValue, 0.01)
	assert.InDelta(t, 160.0, summary.BuiltValue, 0.01)

	// SplitByPurchase in 2026 should only return the 2026 entry
	q2026Split := q2026
	q2026Split.SplitByPurchase = true
	resSplit, err := tRepos.Entities.QueryByGroup(ctx, grp.ID, q2026Split)
	require.NoError(t, err)
	require.Len(t, resSplit.Items, 1)
	assert.Equal(t, "2026-06-10", resSplit.Items[0].PurchaseDate.Time().UTC().Format("2006-01-02"))
}
