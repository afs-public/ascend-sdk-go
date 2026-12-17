package alts_offerings

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ascendsdk "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"github.com/afs-public/ascend-sdk-go/tests/helpers"
)

// The pre-IPO company the generated PreIpoCompanies tests already use.
const preIpoCompanyID = "74c41a5b-b5e0-4509-964f-ca2de584c052"

func TestPreIpoCompanyPrices(t *testing.T) {
	sdk, err := helpers.SetupAscendSDK()
	require.NoError(t, err)
	ctx := context.Background()

	listRes, err := sdk.PreIPOPrices.ListPreIpoCompanyPrices(ctx, preIpoCompanyID, ascendsdk.Int(25), nil, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, listRes.HTTPMeta.Response.StatusCode)
	require.NotNil(t, listRes.ListPreIpoCompanyPricesResponse)

	prices := listRes.ListPreIpoCompanyPricesResponse.PreIpoCompanyPrices
	if len(prices) == 0 || prices[0].PriceID == nil {
		t.Skipf("Pre-IPO company %s has no prices in this environment", preIpoCompanyID)
	}

	getRes, err := sdk.PreIPOPrices.GetPreIpoCompanyPrice(ctx, preIpoCompanyID, *prices[0].PriceID)
	require.NoError(t, err)
	assert.Equal(t, 200, getRes.HTTPMeta.Response.StatusCode)
	require.NotNil(t, getRes.PreIpoCompanyPrice)
	assert.Equal(t, *prices[0].PriceID, *getRes.PreIpoCompanyPrice.PriceID)
}

// firstProspectiveOffering lists prospective offerings and returns the first one,
// skipping the test when the environment has none.
func firstProspectiveOffering(t *testing.T, sdk *ascendsdk.SDK, ctx context.Context) components.AlternativeProspectiveOffering {
	res, err := sdk.AlternativeProspectiveOfferings.ListAlternativeProspectiveOfferings(ctx, ascendsdk.Int(25), nil)
	require.NoError(t, err)
	assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	require.NotNil(t, res.ListAlternativeProspectiveOfferingsResponse)

	offerings := res.ListAlternativeProspectiveOfferingsResponse.AlternativeProspectiveOfferings
	if len(offerings) == 0 || offerings[0].AlternativeProspectiveOfferingID == nil {
		t.Skip("No alternative prospective offerings in this environment")
	}
	return offerings[0]
}

func TestAlternativeProspectiveOfferings(t *testing.T) {
	sdk, err := helpers.SetupAscendSDK()
	require.NoError(t, err)
	ctx := context.Background()

	offering := firstProspectiveOffering(t, sdk, ctx)

	res, err := sdk.AlternativeProspectiveOfferings.GetAlternativeProspectiveOffering(ctx, *offering.AlternativeProspectiveOfferingID)
	require.NoError(t, err)
	assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	require.NotNil(t, res.AlternativeProspectiveOffering)
	assert.Equal(t, *offering.AlternativeProspectiveOfferingID, *res.AlternativeProspectiveOffering.AlternativeProspectiveOfferingID)
}

// TestIndicationOfInterests creates an indication of interest on a listed
// prospective offering for the alts test account, then gets, lists, updates
// and deletes it.
func TestIndicationOfInterests(t *testing.T) {
	sdk, err := helpers.SetupAscendSDK()
	require.NoError(t, err)
	ctx := context.Background()

	offering := firstProspectiveOffering(t, sdk, ctx)
	if offering.PreIpoCompanyID == nil {
		t.Skip("The first prospective offering has no pre-IPO company ID")
	}
	accountID := helpers.ALTS_ACCOUNT_ID

	createRes, err := sdk.IndicationOfInterests.CreateIndicationOfInterest(ctx, accountID, components.IndicationOfInterestCreate{
		Amount:       components.DecimalCreate{Value: ascendsdk.String("10000")},
		CompanyID:    *offering.PreIpoCompanyID,
		OfferingType: components.OfferingTypeProspectiveOffering,
	})
	require.NoError(t, err)
	assert.Equal(t, 200, createRes.HTTPMeta.Response.StatusCode)
	require.NotNil(t, createRes.IndicationOfInterest)
	require.NotNil(t, createRes.IndicationOfInterest.IndicationOfInterestID)
	ioiID := *createRes.IndicationOfInterest.IndicationOfInterestID

	deleted := false
	t.Cleanup(func() {
		if !deleted {
			_, _ = sdk.IndicationOfInterests.DeleteIndicationOfInterest(ctx, accountID, ioiID)
		}
	})

	t.Run("GetIndicationOfInterest", func(t *testing.T) {
		res, err := sdk.IndicationOfInterests.GetIndicationOfInterest(ctx, accountID, ioiID)
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
		require.NotNil(t, res.IndicationOfInterest)
		assert.Equal(t, ioiID, *res.IndicationOfInterest.IndicationOfInterestID)
	})

	t.Run("ListIndicationOfInterests", func(t *testing.T) {
		res, err := sdk.IndicationOfInterests.ListIndicationOfInterests(ctx, accountID, ascendsdk.Int(100), nil)
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
		require.NotNil(t, res.ListIndicationOfInterestsResponse)
		assert.NotEmpty(t, res.ListIndicationOfInterestsResponse.IndicationOfInterests)
	})

	t.Run("UpdateIndicationOfInterest", func(t *testing.T) {
		res, err := sdk.IndicationOfInterests.UpdateIndicationOfInterest(ctx, accountID, ioiID, components.IndicationOfInterestUpdate{
			Amount: &components.DecimalUpdate{Value: ascendsdk.String("15000")},
		}, ascendsdk.String("amount"))
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
		require.NotNil(t, res.IndicationOfInterest)
	})

	t.Run("DeleteIndicationOfInterest", func(t *testing.T) {
		res, err := sdk.IndicationOfInterests.DeleteIndicationOfInterest(ctx, accountID, ioiID)
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
		deleted = true
	})
}
