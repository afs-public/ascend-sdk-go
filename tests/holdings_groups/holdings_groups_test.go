package holdings_groups

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ascendsdk "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"github.com/afs-public/ascend-sdk-go/models/operations"
	"github.com/afs-public/ascend-sdk-go/models/sdkerrors"
	"github.com/afs-public/ascend-sdk-go/tests/helpers"
)

// A holdings group hangs off an existing foreign legal-entity account. UAT has
// no shared fixture for one yet, so these come from the environment and the
// tests skip when they are not set:
//
//	HOLDINGS_GROUP_PARENT_ACCOUNT_ID  the parent foreign legal-entity account
//	HOLDINGS_GROUP_LEGAL_ENTITY_ID    the legal entity that owns that account
//	ACCOUNT_GROUP_ID                  must match the parent account's group
type fixture struct {
	t   *testing.T
	sdk *ascendsdk.SDK
	ctx context.Context
}

func setup(t *testing.T) *fixture {
	parentAccountID := os.Getenv("HOLDINGS_GROUP_PARENT_ACCOUNT_ID")
	legalEntityID := os.Getenv("HOLDINGS_GROUP_LEGAL_ENTITY_ID")
	if parentAccountID == "" || legalEntityID == "" || os.Getenv("ACCOUNT_GROUP_ID") == "" {
		t.Skip("Set HOLDINGS_GROUP_PARENT_ACCOUNT_ID, HOLDINGS_GROUP_LEGAL_ENTITY_ID and ACCOUNT_GROUP_ID to run the holdings group tests")
	}
	sdk, err := helpers.SetupAscendSDK()
	require.NoError(t, err)
	return &fixture{t: t, sdk: sdk, ctx: context.Background()}
}

func (f *fixture) createHoldingsGroup() string {
	res, err := f.sdk.HoldingsGroupManagement.CreateHoldingsGroup(f.ctx, components.CreateHoldingsGroupRequestCreate{
		HoldingsGroup: components.HoldingsGroupCreate{
			AccountGroupID: os.Getenv("ACCOUNT_GROUP_ID"),
		},
		LegalEntityID:   os.Getenv("HOLDINGS_GROUP_LEGAL_ENTITY_ID"),
		ParentAccountID: os.Getenv("HOLDINGS_GROUP_PARENT_ACCOUNT_ID"),
	})
	require.NoError(f.t, err)
	assert.Equal(f.t, 200, res.HTTPMeta.Response.StatusCode)
	require.NotNil(f.t, res.HoldingsGroup)
	require.NotNil(f.t, res.HoldingsGroup.HoldingsGroupID)
	return *res.HoldingsGroup.HoldingsGroupID
}

// lastSegment returns the ID at the end of a resource name such as
// holdingsGroups/{holdings_group}/deposits/{deposit}.
func lastSegment(name *string) string {
	parts := strings.Split(*name, "/")
	return parts[len(parts)-1]
}

func (f *fixture) createDeposit(holdingsGroupID, amount string) string {
	res, err := f.sdk.HoldingsGroupTransfers.CreateHoldingsGroupDeposit(f.ctx, holdingsGroupID, components.HoldingsGroupDepositCreate{
		Amount:           components.DecimalCreate{Value: ascendsdk.String(amount)},
		ClientTransferID: uuid.New().String(),
	})
	require.NoError(f.t, err)
	assert.Equal(f.t, 200, res.HTTPMeta.Response.StatusCode)
	require.NotNil(f.t, res.HoldingsGroupDeposit)
	require.NotNil(f.t, res.HoldingsGroupDeposit.Name)
	return lastSegment(res.HoldingsGroupDeposit.Name)
}

func (f *fixture) createWithdrawal(holdingsGroupID, amount string) string {
	res, err := f.sdk.HoldingsGroupTransfers.CreateHoldingsGroupWithdrawal(f.ctx, holdingsGroupID, components.HoldingsGroupWithdrawalCreate{
		Amount:           &components.DecimalCreate{Value: ascendsdk.String(amount)},
		ClientTransferID: uuid.New().String(),
	})
	require.NoError(f.t, err)
	assert.Equal(f.t, 200, res.HTTPMeta.Response.StatusCode)
	require.NotNil(f.t, res.HoldingsGroupWithdrawal)
	require.NotNil(f.t, res.HoldingsGroupWithdrawal.Name)
	return lastSegment(res.HoldingsGroupWithdrawal.Name)
}

func depositName(holdingsGroupID, depositID string) string {
	return "holdingsGroups/" + holdingsGroupID + "/deposits/" + depositID
}

func withdrawalName(holdingsGroupID, withdrawalID string) string {
	return "holdingsGroups/" + holdingsGroupID + "/withdrawals/" + withdrawalID
}

// TestHoldingsGroups runs one holdings group through its lifecycle: create,
// get, list, enroll, deposits and withdrawals (cancelled, force-approved and
// force-rejected), restrictions, enrollments, entitlements, and close. Subtests run in order and share
// the group.
func TestHoldingsGroups(t *testing.T) {
	f := setup(t)
	sdk, ctx := f.sdk, f.ctx

	holdingsGroupID := f.createHoldingsGroup()
	holdingsGroupName := "holdingsGroups/" + holdingsGroupID

	t.Run("GetHoldingsGroup", func(t *testing.T) {
		res, err := sdk.HoldingsGroupManagement.GetHoldingsGroup(ctx, holdingsGroupID)
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
		require.NotNil(t, res.HoldingsGroup)
		assert.Equal(t, holdingsGroupID, *res.HoldingsGroup.HoldingsGroupID)
	})

	t.Run("ListHoldingsGroups", func(t *testing.T) {
		res, err := sdk.HoldingsGroupManagement.ListHoldingsGroups(ctx, ascendsdk.Int(25), nil, nil)
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
		require.NotNil(t, res.ListHoldingsGroupsResponse)
		assert.NotEmpty(t, res.ListHoldingsGroupsResponse.HoldingsGroups)
	})

	t.Run("EnrollHoldingsGroup", func(t *testing.T) {
		res, err := sdk.HoldingsGroupManagement.EnrollHoldingsGroup(ctx, holdingsGroupID, components.EnrollHoldingsGroupRequestCreate{
			Name: holdingsGroupName,
			Enrollment: components.EnrollmentCreate{
				Type: components.EnrollmentCreateTypeRegistrationHoldingsGroup,
				HoldingsGroupEnrollmentMetadata: &components.HoldingsGroupEnrollmentMetadataCreate{
					LegalTaxRegionCode:      "GB",
					TreatyRegionCode:        "GB",
					TreatyBenefitsRequested: ascendsdk.Bool(true),
					W8Certified:             ascendsdk.Bool(true),
				},
			},
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	})

	t.Run("ListRestrictions", func(t *testing.T) {
		res, err := sdk.HoldingsGroupManagement.ListRestrictions(ctx, operations.AccountsListRestrictions1Request{
			HoldingsGroupID: holdingsGroupID,
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	})

	t.Run("CancelHoldingsGroupDeposit", func(t *testing.T) {
		depositID := f.createDeposit(holdingsGroupID, "100.00")

		getRes, err := sdk.HoldingsGroupTransfers.GetHoldingsGroupDeposit(ctx, holdingsGroupID, depositID)
		require.NoError(t, err)
		assert.Equal(t, 200, getRes.HTTPMeta.Response.StatusCode)
		require.NotNil(t, getRes.HoldingsGroupDeposit)

		res, err := sdk.HoldingsGroupTransfers.CancelHoldingsGroupDeposit(ctx, holdingsGroupID, depositID, components.CancelHoldingsGroupDepositRequestCreate{
			Name:   depositName(holdingsGroupID, depositID),
			Reason: ascendsdk.String("SDK test"),
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	})

	t.Run("ForceRejectHoldingsGroupDeposit", func(t *testing.T) {
		depositID := f.createDeposit(holdingsGroupID, "100.00")

		res, err := sdk.TestSimulation.ForceRejectHoldingsGroupDeposit(ctx, holdingsGroupID, depositID, components.ForceRejectHoldingsGroupDepositRequestCreate{
			Name:   depositName(holdingsGroupID, depositID),
			Reason: ascendsdk.String("SDK test"),
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	})

	// The approved deposit funds the approved withdrawal below, which takes the
	// same amount back out so the group can close with a zero balance.
	t.Run("ForceApproveHoldingsGroupDeposit", func(t *testing.T) {
		depositID := f.createDeposit(holdingsGroupID, "100.00")

		res, err := sdk.TestSimulation.ForceApproveHoldingsGroupDeposit(ctx, holdingsGroupID, depositID, components.ForceApproveHoldingsGroupDepositRequestCreate{
			Name: depositName(holdingsGroupID, depositID),
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	})

	t.Run("CancelHoldingsGroupWithdrawal", func(t *testing.T) {
		withdrawalID := f.createWithdrawal(holdingsGroupID, "10.00")

		getRes, err := sdk.HoldingsGroupTransfers.GetHoldingsGroupWithdrawal(ctx, holdingsGroupID, withdrawalID)
		require.NoError(t, err)
		assert.Equal(t, 200, getRes.HTTPMeta.Response.StatusCode)
		require.NotNil(t, getRes.HoldingsGroupWithdrawal)

		res, err := sdk.HoldingsGroupTransfers.CancelHoldingsGroupWithdrawal(ctx, holdingsGroupID, withdrawalID, components.CancelHoldingsGroupWithdrawalRequestCreate{
			Name:   withdrawalName(holdingsGroupID, withdrawalID),
			Reason: ascendsdk.String("SDK test"),
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	})

	t.Run("ForceRejectHoldingsGroupWithdrawal", func(t *testing.T) {
		withdrawalID := f.createWithdrawal(holdingsGroupID, "10.00")

		res, err := sdk.TestSimulation.ForceRejectHoldingsGroupWithdrawal(ctx, holdingsGroupID, withdrawalID, components.ForceRejectHoldingsGroupWithdrawalRequestCreate{
			Name:   withdrawalName(holdingsGroupID, withdrawalID),
			Reason: ascendsdk.String("SDK test"),
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	})

	t.Run("ForceApproveHoldingsGroupWithdrawal", func(t *testing.T) {
		withdrawalID := f.createWithdrawal(holdingsGroupID, "100.00")

		res, err := sdk.TestSimulation.ForceApproveHoldingsGroupWithdrawal(ctx, holdingsGroupID, withdrawalID, components.ForceApproveHoldingsGroupWithdrawalRequestCreate{
			Name: withdrawalName(holdingsGroupID, withdrawalID),
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	})

	t.Run("ListAvailableEnrollments", func(t *testing.T) {
		res, err := sdk.HoldingsGroupManagement.ListAvailableEnrollments(ctx, holdingsGroupID, ascendsdk.Int(25), nil, nil)
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
		require.NotNil(t, res.ListAvailableEnrollmentsResponse)
	})

	t.Run("ListEntitlements", func(t *testing.T) {
		res, err := sdk.HoldingsGroupManagement.ListEntitlements(ctx, holdingsGroupID, ascendsdk.Int(25), nil)
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
		require.NotNil(t, res.ListEntitlementsResponse)
	})

	// A restriction ID is its restriction code, as on accounts. The restriction
	// is ended straight away so it can't affect the close below.
	t.Run("CreateRestrictionAndEndRestriction", func(t *testing.T) {
		const restrictionCode = "TRADING_LIQUIDATION_ONLY_BY_CORRESPONDENT"
		createRes, err := sdk.HoldingsGroupManagement.CreateRestriction(ctx, holdingsGroupID, components.RestrictionCreate{
			CreateReason:    "SDK test",
			RestrictionCode: restrictionCode,
		})
		require.NoError(t, err)
		assert.Equal(t, 200, createRes.HTTPMeta.Response.StatusCode)
		require.NotNil(t, createRes.Restriction)
		require.NotNil(t, createRes.Restriction.RestrictionCode)
		assert.Equal(t, restrictionCode, *createRes.Restriction.RestrictionCode)

		endRes, err := sdk.HoldingsGroupManagement.EndRestriction(ctx, holdingsGroupID, *createRes.Restriction.RestrictionCode, components.EndRestrictionRequestCreate{
			Reason: "SDK test",
		})
		require.NoError(t, err)
		assert.Equal(t, 200, endRes.HTTPMeta.Response.StatusCode)
	})

	// Deactivates the first active enrollment that isn't the group's
	// registration. Deactivating the registration would leave the group
	// unusable, so the test skips when no other enrollment is active.
	t.Run("ListEnrollmentsAndDeactivateEnrollment", func(t *testing.T) {
		listRes, err := sdk.HoldingsGroupManagement.ListEnrollments(ctx, holdingsGroupID, ascendsdk.Int(100), nil)
		require.NoError(t, err)
		assert.Equal(t, 200, listRes.HTTPMeta.Response.StatusCode)
		require.NotNil(t, listRes.ListEnrollmentsResponse)

		var enrollmentID *string
		for _, e := range listRes.ListEnrollmentsResponse.Enrollments {
			if e.EnrollmentID == nil || e.Type == nil || e.State == nil {
				continue
			}
			if *e.State == components.EnrollmentStateActive && !strings.HasPrefix(string(*e.Type), "REGISTRATION_") {
				enrollmentID = e.EnrollmentID
				break
			}
		}
		if enrollmentID == nil {
			t.Skip("The holdings group has no active non-registration enrollment to deactivate")
		}

		res, err := sdk.HoldingsGroupManagement.DeactivateEnrollment(ctx, holdingsGroupID, components.DeactivateEnrollmentRequestCreate{
			EnrollmentID: enrollmentID,
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
		require.NotNil(t, res.Enrollment)
	})

	t.Run("CloseHoldingsGroup", func(t *testing.T) {
		res, err := sdk.HoldingsGroupManagement.CloseHoldingsGroup(ctx, holdingsGroupID, components.CloseHoldingsGroupRequestCreate{
			Name: holdingsGroupName,
		})
		require.NoError(t, err)
		assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	})
}

// TestLocateHoldingsGroupReport looks up yesterday's holdings group
// reconciliation report for the test correspondent. The report only exists on
// days a reconciliation ran, so NOT_FOUND skips the test.
func TestLocateHoldingsGroupReport(t *testing.T) {
	correspondentID := os.Getenv("CORRESPONDENT_ID")
	if correspondentID == "" {
		t.Skip("Set CORRESPONDENT_ID to run the holdings group report test")
	}
	sdk, err := helpers.SetupAscendSDK()
	require.NoError(t, err)
	ctx := context.Background()

	day := time.Now().AddDate(0, 0, -1)
	res, err := sdk.HoldingsGroupTransfers.LocateHoldingsGroupReport(ctx, operations.HoldingsGroupReconReportsLocateHoldingsGroupReportRequest{
		CorrespondentID:  correspondentID,
		ProcessDateYear:  ascendsdk.Int(day.Year()),
		ProcessDateMonth: ascendsdk.Int(int(day.Month())),
		ProcessDateDay:   ascendsdk.Int(day.Day()),
	})
	var statusErr *sdkerrors.Status
	if errors.As(err, &statusErr) && statusErr.Code != nil && *statusErr.Code == 5 {
		t.Skipf("No holdings group report for %s on %s", correspondentID, day.Format("2006-01-02"))
	}
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.HTTPMeta.Response.StatusCode)
	require.NotNil(t, res.LocateHoldingsGroupReportResponse)
}
