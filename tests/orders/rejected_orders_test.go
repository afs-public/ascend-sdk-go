package orders

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ascendsdk "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"github.com/afs-public/ascend-sdk-go/tests/helpers"
)

// skipUnlessReportingEnabled skips the test unless SDK_TEST_REPORT_REJECTED_ORDERS
// is "true". Each ReportRejected* call has Apex file a CAT report, so these tests
// only run when someone opts in.
func skipUnlessReportingEnabled(t *testing.T) {
	t.Helper()
	if os.Getenv("SDK_TEST_REPORT_REJECTED_ORDERS") != "true" {
		t.Skip("set SDK_TEST_REPORT_REJECTED_ORDERS=true to run; each call files a CAT report")
	}
}

// rejectionTimes returns client_received_time < client_sent_time <
// cancel_confirmed_time, all within the last few minutes, as the
// ReportRejected* methods require.
func rejectionTimes() (received, sent, cancelConfirmed time.Time) {
	now := time.Now().UTC()
	return now.Add(-3 * time.Minute), now.Add(-2 * time.Minute), now.Add(-1 * time.Minute)
}

func todayDate() components.DateCreate {
	now := time.Now()
	return components.DateCreate{
		Year:  ascendsdk.Int(now.Year()),
		Month: ascendsdk.Int(int(now.Month())),
		Day:   ascendsdk.Int(now.Day()),
	}
}

// TestReportRejectedOrder reports an equity order that the correspondent
// rejected before it reached Apex. Apex files a CAT report for it; no order is
// created.
func TestReportRejectedOrder(t *testing.T) {
	skipUnlessReportingEnabled(t)
	sdk, err := helpers.SetupAscendSDK()
	require.NoError(t, err)
	ctx := context.Background()

	accountID := helpers.WITHDRAWAL_ACCOUNT_ID
	received, sent, cancelConfirmed := rejectionTimes()
	orderDate := todayDate()

	res, err := sdk.Orders.ReportRejectedOrder(ctx, accountID, components.ReportRejectedOrderRequestCreate{
		Parent: "accounts/" + accountID,
		Order: components.OrderCreate{
			AssetType:          components.AssetTypeEquity,
			ClientOrderID:      uuid.New().String(),
			Identifier:         "SBUX",
			IdentifierType:     components.OrderCreateIdentifierTypeSymbol,
			OrderDate:          &orderDate,
			OrderType:          components.OrderTypeMarket,
			Quantity:           &components.DecimalCreate{Value: ascendsdk.String("1")},
			Side:               components.SideBuy,
			TimeInForce:        components.TimeInForceDay,
			ClientReceivedTime: &received,
			ClientSentTime:     &sent,
		},
		CancelConfirmedTime: &cancelConfirmed,
		RejectInitiator:     components.RejectInitiatorFirm,
		RejectReason:        ascendsdk.String("SDK test: rejected by the correspondent"),
	})
	require.NoError(t, err)
	assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	assert.NotNil(t, res.ReportRejectedOrderResponse)
}

// TestReportRejectedOptionOrder does the same for a single-leg option order.
func TestReportRejectedOptionOrder(t *testing.T) {
	skipUnlessReportingEnabled(t)
	sdk, err := helpers.SetupAscendSDK()
	require.NoError(t, err)
	ctx := context.Background()

	accountID := helpers.WITHDRAWAL_ACCOUNT_ID
	received, sent, cancelConfirmed := rejectionTimes()

	res, err := sdk.OptionOrders.ReportRejectedOptionOrder(ctx, accountID, components.ReportRejectedOptionOrderRequestCreate{
		Parent: "accounts/" + accountID,
		OptionOrder: components.OptionOrderCreate{
			BrokerCapacity: components.OptionOrderCreateBrokerCapacityAgency,
			ClientOrderID:  uuid.New().String(),
			CurrencyCode:   "USD",
			Legs: []components.OptionOrderLegCreate{
				{
					AssetType:      components.OptionOrderLegCreateAssetTypeOption,
					Identifier:     "SBUX250221C00084000",
					IdentifierType: components.OptionOrderLegCreateIdentifierTypeOsi,
					RatioQuantity:  1,
					Side:           components.OptionOrderLegCreateSideBuy,
					SideModifier:   components.SideModifierOpen,
				},
			},
			LimitPrice:         &components.DecimalCreate{Value: ascendsdk.String("5.00")},
			OrderDate:          todayDate(),
			OrderType:          components.OptionOrderCreateOrderTypeLimit,
			PriceDirection:     components.PriceDirectionDebit,
			Quantity:           components.DecimalCreate{Value: ascendsdk.String("1")},
			TimeInForce:        components.OptionOrderCreateTimeInForceDay,
			ClientReceivedTime: &received,
			ClientSentTime:     &sent,
		},
		CancelConfirmedTime: &cancelConfirmed,
		RejectInitiator:     components.ReportRejectedOptionOrderRequestCreateRejectInitiatorFirm,
		RejectReason:        ascendsdk.String("SDK test: rejected by the correspondent"),
	})
	require.NoError(t, err)
	assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	assert.NotNil(t, res.ReportRejectedOptionOrderResponse)
}
