package repo

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
)

func createBuildTestPart(t *testing.T, gid uuid.UUID, name string, qty float64, unitPrice float64) EntityOut {
	t.Helper()
	ctx := context.Background()

	et, err := tRepos.EntityTypes.GetDefault(ctx, gid, false)
	require.NoError(t, err)

	created, err := tRepos.Entities.Create(ctx, gid, EntityCreate{
		Name:         name,
		Quantity:     qty,
		EntityTypeID: et.ID,
		Manufacturer: "TestMfg",
		ModelNumber:  "M-" + name,
	})
	require.NoError(t, err)

	updated, err := tRepos.Entities.UpdateByGroup(ctx, gid, EntityUpdate{
		ID:            created.ID,
		Name:          created.Name,
		Quantity:      qty,
		PurchasePrice: unitPrice,
		EntityTypeID:  et.ID,
	})
	require.NoError(t, err)
	return updated
}

func TestBuildRepository_CRUDAndCalculations(t *testing.T) {
	ctx := context.Background()

	rpi := createBuildTestPart(t, tGroup.ID, "Raspberry Pi 5", 3, 80.0)
	servo := createBuildTestPart(t, tGroup.ID, "Servo SG90", 6, 5.5)
	sensor := createBuildTestPart(t, tGroup.ID, "LiDAR Sensor", 1, 120.0)

	// Create build requiring 1x Pi, 4x Servo, 2x Sensor (shortage on Sensor = 1)
	created, err := tRepos.Builds.Create(ctx, tGroup.ID, BuildCreate{
		Name:        "Robot Mk1",
		Description: "Autonomous rover prototype",
		Items: []BuildItemInput{
			{ItemID: rpi.ID, Quantity: 1, Notes: "Main controller"},
			{ItemID: servo.ID, Quantity: 4, Notes: "Wheel actuators"},
			{ItemID: sensor.ID, Quantity: 2, Notes: "Front & rear"},
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Builds.Delete(ctx, tGroup.ID, created.ID, false)
	})

	assert.Equal(t, "Robot Mk1", created.Name)
	assert.Equal(t, "draft", created.Status)
	assert.False(t, created.StockConsumed)
	assert.Equal(t, 3, created.ItemCount)
	assert.Equal(t, 7, created.TotalPartQuantity)
	assert.InDelta(t, 80.0*1+5.5*4+120.0*2, created.TotalCost, 1e-9)
	assert.True(t, created.HasShortage)
	assert.Equal(t, 1, created.ShortageCount)
	assert.Equal(t, 0, created.BuildableCount)

	// Update BOM to only use 1x Sensor -> no shortage, buildableCount = min(3/1=3, 6/4=1, 1/1=1) = 1
	updatedItems := []BuildItemInput{
		{ItemID: rpi.ID, Quantity: 1, Notes: "Main controller"},
		{ItemID: servo.ID, Quantity: 4, Notes: "Wheel actuators"},
		{ItemID: sensor.ID, Quantity: 1, Notes: "Front only"},
	}
	updated, err := tRepos.Builds.Update(ctx, tGroup.ID, BuildUpdate{
		ID:          created.ID,
		Name:        "Robot Mk1 Rev2",
		Description: "Updated BOM",
		Items:       &updatedItems,
	})
	require.NoError(t, err)
	assert.Equal(t, "Robot Mk1 Rev2", updated.Name)
	assert.False(t, updated.HasShortage)
	assert.Equal(t, 0, updated.ShortageCount)
	assert.Equal(t, 1, updated.BuildableCount)
	assert.InDelta(t, 80.0*1+5.5*4+120.0*1, updated.TotalCost, 1e-9)

	// List includes the build
	list, err := tRepos.Builds.GetAll(ctx, tGroup.ID)
	require.NoError(t, err)
	found := false
	for _, s := range list {
		if s.ID == created.ID {
			found = true
			assert.Equal(t, "Robot Mk1 Rev2", s.Name)
			assert.Equal(t, 1, s.BuildableCount)
		}
	}
	assert.True(t, found)

	// Duplicate itemId rejected
	_, err = tRepos.Builds.Create(ctx, tGroup.ID, BuildCreate{
		Name: "Dup Build",
		Items: []BuildItemInput{
			{ItemID: rpi.ID, Quantity: 1},
			{ItemID: rpi.ID, Quantity: 2},
		},
	})
	require.Error(t, err)
	var reqErr *validate.RequestError
	require.ErrorAs(t, err, &reqErr)
	assert.Equal(t, http.StatusBadRequest, reqErr.Status)
}

func TestBuildRepository_ConsumeReleaseAndGuards(t *testing.T) {
	ctx := context.Background()

	mcu := createBuildTestPart(t, tGroup.ID, "ESP32-S3", 5, 10.0)
	motor := createBuildTestPart(t, tGroup.ID, "BLDC Motor", 2, 25.0)

	// Build needing 3 motors (shortage: only 2 in stock)
	b, err := tRepos.Builds.Create(ctx, tGroup.ID, BuildCreate{
		Name: "Drone Frame",
		Items: []BuildItemInput{
			{ItemID: mcu.ID, Quantity: 1},
			{ItemID: motor.ID, Quantity: 3},
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Builds.Delete(ctx, tGroup.ID, b.ID, false)
	})

	// Consume must fail atomically and leave quantities untouched
	_, err = tRepos.Builds.Consume(ctx, tGroup.ID, b.ID, false)
	require.Error(t, err)
	var reqErr *validate.RequestError
	require.ErrorAs(t, err, &reqErr)
	assert.Equal(t, http.StatusConflict, reqErr.Status)

	mcuAfterFail, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, mcu.ID)
	require.NoError(t, err)
	assert.InDelta(t, 5.0, mcuAfterFail.Quantity, 1e-9)

	// Reduce motor requirement to 2 and consume
	okItems := []BuildItemInput{
		{ItemID: mcu.ID, Quantity: 1},
		{ItemID: motor.ID, Quantity: 2},
	}
	_, err = tRepos.Builds.Update(ctx, tGroup.ID, BuildUpdate{
		ID:    b.ID,
		Name:  b.Name,
		Items: &okItems,
	})
	require.NoError(t, err)

	consumed, err := tRepos.Builds.Consume(ctx, tGroup.ID, b.ID, false)
	require.NoError(t, err)
	assert.True(t, consumed.StockConsumed)
	assert.Equal(t, "built", consumed.Status)
	assert.NotNil(t, consumed.ConsumedAt)

	mcuAfterConsume, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, mcu.ID)
	require.NoError(t, err)
	assert.InDelta(t, 4.0, mcuAfterConsume.Quantity, 1e-9)

	motorAfterConsume, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, motor.ID)
	require.NoError(t, err)
	assert.InDelta(t, 0.0, motorAfterConsume.Quantity, 1e-9)

	// Double consume must return 409 Conflict
	_, err = tRepos.Builds.Consume(ctx, tGroup.ID, b.ID, false)
	require.Error(t, err)
	require.ErrorAs(t, err, &reqErr)
	assert.Equal(t, http.StatusConflict, reqErr.Status)

	// Modifying BOM items while consumed must return 409 Conflict
	changedItems := []BuildItemInput{
		{ItemID: mcu.ID, Quantity: 2},
		{ItemID: motor.ID, Quantity: 2},
	}
	_, err = tRepos.Builds.Update(ctx, tGroup.ID, BuildUpdate{
		ID:    b.ID,
		Name:  "Drone Frame v2",
		Items: &changedItems,
	})
	require.Error(t, err)
	require.ErrorAs(t, err, &reqErr)
	assert.Equal(t, http.StatusConflict, reqErr.Status)

	// Updating name/description while keeping identical BOM items is allowed
	metaUpdated, err := tRepos.Builds.Update(ctx, tGroup.ID, BuildUpdate{
		ID:          b.ID,
		Name:        "Drone Frame v2",
		Description: "Completed assembly",
		Status:      "built",
		Items:       &okItems,
	})
	require.NoError(t, err)
	assert.Equal(t, "Drone Frame v2", metaUpdated.Name)

	// Release stock restores quantities and transitions to disassembled
	released, err := tRepos.Builds.Release(ctx, tGroup.ID, b.ID)
	require.NoError(t, err)
	assert.False(t, released.StockConsumed)
	assert.Equal(t, "disassembled", released.Status)

	mcuAfterRelease, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, mcu.ID)
	require.NoError(t, err)
	assert.InDelta(t, 5.0, mcuAfterRelease.Quantity, 1e-9)

	motorAfterRelease, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, motor.ID)
	require.NoError(t, err)
	assert.InDelta(t, 2.0, motorAfterRelease.Quantity, 1e-9)

	// Releasing again when not consumed returns 409 Conflict
	_, err = tRepos.Builds.Release(ctx, tGroup.ID, b.ID)
	require.Error(t, err)
	require.ErrorAs(t, err, &reqErr)
	assert.Equal(t, http.StatusConflict, reqErr.Status)
}

func TestBuildRepository_DeleteWithReleaseStock(t *testing.T) {
	ctx := context.Background()

	part := createBuildTestPart(t, tGroup.ID, "Buck Converter", 10, 3.0)

	b1, err := tRepos.Builds.Create(ctx, tGroup.ID, BuildCreate{
		Name:  "Power Board A",
		Items: []BuildItemInput{{ItemID: part.ID, Quantity: 4}},
	})
	require.NoError(t, err)
	_, err = tRepos.Builds.Consume(ctx, tGroup.ID, b1.ID, false)
	require.NoError(t, err)

	// Stock is now 6; deleting with releaseStock=true must restore to 10
	require.NoError(t, tRepos.Builds.Delete(ctx, tGroup.ID, b1.ID, true))
	afterRestore, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, part.ID)
	require.NoError(t, err)
	assert.InDelta(t, 10.0, afterRestore.Quantity, 1e-9)

	// Consume 4 again (stock -> 6), then delete with releaseStock=false (remains 6)
	b2, err := tRepos.Builds.Create(ctx, tGroup.ID, BuildCreate{
		Name:  "Power Board B",
		Items: []BuildItemInput{{ItemID: part.ID, Quantity: 4}},
	})
	require.NoError(t, err)
	_, err = tRepos.Builds.Consume(ctx, tGroup.ID, b2.ID, false)
	require.NoError(t, err)

	require.NoError(t, tRepos.Builds.Delete(ctx, tGroup.ID, b2.ID, false))
	afterNoRestore, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, part.ID)
	require.NoError(t, err)
	assert.InDelta(t, 6.0, afterNoRestore.Quantity, 1e-9)
}

func TestBuildRepository_ReverseLookupAndCrossTenantIsolation(t *testing.T) {
	ctx := context.Background()

	capPart := createBuildTestPart(t, tGroup.ID, "100uF Cap", 50, 0.2)

	b1, err := tRepos.Builds.Create(ctx, tGroup.ID, BuildCreate{
		Name:  "Amp Board",
		Items: []BuildItemInput{{ItemID: capPart.ID, Quantity: 6, Notes: "C1-C6"}},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tRepos.Builds.Delete(ctx, tGroup.ID, b1.ID, false) })

	b2, err := tRepos.Builds.Create(ctx, tGroup.ID, BuildCreate{
		Name:  "Filter Module",
		Items: []BuildItemInput{{ItemID: capPart.ID, Quantity: 4, Notes: "Decoupling"}},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tRepos.Builds.Delete(ctx, tGroup.ID, b2.ID, false) })

	usage, err := tRepos.Builds.GetBuildsByItemID(ctx, tGroup.ID, capPart.ID)
	require.NoError(t, err)
	assert.Equal(t, capPart.ID, usage.ItemID)
	assert.Equal(t, 2, usage.BuildCount)
	assert.Equal(t, 10, usage.TotalQuantity)
	assert.Len(t, usage.Builds, 2)

	// Cross-tenant isolation: another group cannot see or use capPart or b1
	otherGroup, err := tRepos.Groups.GroupCreate(ctx, "other-build-group", uuid.Nil)
	require.NoError(t, err)

	_, err = tRepos.Builds.GetOne(ctx, otherGroup.ID, b1.ID)
	require.Error(t, err)
	assert.True(t, ent.IsNotFound(err))

	_, err = tRepos.Builds.GetBuildsByItemID(ctx, otherGroup.ID, capPart.ID)
	require.Error(t, err)
	assert.True(t, ent.IsNotFound(err))

	_, err = tRepos.Builds.Create(ctx, otherGroup.ID, BuildCreate{
		Name:  "Cross-tenant steal",
		Items: []BuildItemInput{{ItemID: capPart.ID, Quantity: 1}},
	})
	require.Error(t, err)
	assert.True(t, ent.IsNotFound(err))
}

func TestBuildRepository_ForceConsumeStockAndBuiltValueStats(t *testing.T) {
	ctx := context.Background()

	// Create an isolated group so StatsGroup values are exact
	grp, err := tRepos.Groups.GroupCreate(ctx, "stats-build-group", uuid.Nil)
	require.NoError(t, err)

	// 1 part with qty=2, unitPrice=50 -> initial StockValue=100, BuiltValue=0, TotalItemPrice=100
	board := createBuildTestPart(t, grp.ID, "Controller Board", 2, 50.0)

	statsBefore, err := tRepos.Groups.StatsGroup(ctx, grp.ID)
	require.NoError(t, err)
	assert.InDelta(t, 100.0, statsBefore.StockValue, 1e-9)
	assert.InDelta(t, 0.0, statsBefore.BuiltValue, 1e-9)
	assert.InDelta(t, 100.0, statsBefore.TotalItemPrice, 1e-9)

	// Build 1 uses 2 units (consumes all available)
	b1, err := tRepos.Builds.Create(ctx, grp.ID, BuildCreate{
		Name:  "Rover A",
		Items: []BuildItemInput{{ItemID: board.ID, Quantity: 2}},
	})
	require.NoError(t, err)
	_, err = tRepos.Builds.Consume(ctx, grp.ID, b1.ID, false)
	require.NoError(t, err)

	// Now StockValue=0, BuiltValue=100, TotalItemPrice=100
	statsAfterConsume, err := tRepos.Groups.StatsGroup(ctx, grp.ID)
	require.NoError(t, err)
	assert.InDelta(t, 0.0, statsAfterConsume.StockValue, 1e-9)
	assert.InDelta(t, 100.0, statsAfterConsume.BuiltValue, 1e-9)
	assert.InDelta(t, 100.0, statsAfterConsume.TotalItemPrice, 1e-9)

	// Check 3 stock quantities: TotalStock=2, UsedInBuilds=2, Available=0
	b1Detail, err := tRepos.Builds.GetOne(ctx, grp.ID, b1.ID)
	require.NoError(t, err)
	require.Len(t, b1Detail.Items, 1)
	assert.InDelta(t, 2.0, b1Detail.Items[0].TotalStock, 1e-9)
	assert.Equal(t, 2, b1Detail.Items[0].UsedInBuilds)
	assert.InDelta(t, 0.0, b1Detail.Items[0].Available, 1e-9)

	// Force consume another build requiring 1 unit even though available=0
	b2, err := tRepos.Builds.Create(ctx, grp.ID, BuildCreate{
		Name:  "Rover B",
		Items: []BuildItemInput{{ItemID: board.ID, Quantity: 1}},
	})
	require.NoError(t, err)
	b2Forced, err := tRepos.Builds.Consume(ctx, grp.ID, b2.ID, true)
	require.NoError(t, err)
	assert.True(t, b2Forced.StockConsumed)
	assert.Equal(t, "built", b2Forced.Status)

	// Reverse lookup reflects total consumed=3, available=-1, totalStock=2
	usage, err := tRepos.Builds.GetBuildsByItemID(ctx, grp.ID, board.ID)
	require.NoError(t, err)
	assert.Equal(t, 3, usage.ConsumedQuantity)
	assert.InDelta(t, -1.0, usage.AvailableQuantity, 1e-9)
	assert.InDelta(t, 2.0, usage.TotalStock, 1e-9)
}
