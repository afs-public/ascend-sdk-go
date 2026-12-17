package accounts

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ascendsdk "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/operations"
	"github.com/afs-public/ascend-sdk-go/tests/helpers"
)

func TestListRestrictions(t *testing.T) {
	sdk, err := helpers.SetupAscendSDK()
	require.NoError(t, err)
	ctx := context.Background()

	res, err := sdk.AccountManagement.ListRestrictions(ctx, operations.AccountsListRestrictionsRequest{
		AccountID: helpers.WITHDRAWAL_ACCOUNT_ID,
		PageSize:  ascendsdk.Int(25),
	})
	require.NoError(t, err)
	assert.Equal(t, 200, res.HTTPMeta.Response.StatusCode)
	require.NotNil(t, res.ListRestrictionsResponse)
}
