# HoldingsGroupTransfers
(*HoldingsGroupTransfers*)

## Overview

### Available Operations

* [CreateHoldingsGroupDeposit](#createholdingsgroupdeposit) - Create Holdings Group Deposit
* [GetHoldingsGroupDeposit](#getholdingsgroupdeposit) - Get Holdings Group Deposit
* [CancelHoldingsGroupDeposit](#cancelholdingsgroupdeposit) - Cancel Holdings Group Deposit
* [CreateHoldingsGroupWithdrawal](#createholdingsgroupwithdrawal) - Create Holdings Group Withdrawal
* [GetHoldingsGroupWithdrawal](#getholdingsgroupwithdrawal) - Get Holdings Group Withdrawal
* [CancelHoldingsGroupWithdrawal](#cancelholdingsgroupwithdrawal) - Cancel Holdings Group Withdrawal
* [LocateHoldingsGroupReport](#locateholdingsgroupreport) - Locate Holdings Group Report

## CreateHoldingsGroupDeposit

Creates a Holdings Group deposit

### Example Usage

<!-- UsageSnippet language="go" operationID="HoldingsGroupDeposits_CreateHoldingsGroupDeposit" method="post" path="/transfers/v1/holdingsGroups/{holdingsGroup_id}/deposits" -->
```go
package main

import(
	"context"
	ascendsdkgo "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    s := ascendsdkgo.New(
        ascendsdkgo.WithSecurity(components.Security{
            APIKey: ascendsdkgo.String("ABCDEFGHIJ0123456789abcdefghij0123456789"),
            ServiceAccountCreds: &components.ServiceAccountCreds{
                PrivateKey: "-----BEGIN PRIVATE KEY--{OMITTED FOR BREVITY}",
                Name: "FinFirm",
                Organization: "correspondents/00000000-0000-0000-0000-000000000000",
                Type: "serviceAccount",
            },
        }),
    )

    res, err := s.HoldingsGroupTransfers.CreateHoldingsGroupDeposit(ctx, "01H8FB90ZRRFWXB4XC2JPJ1D4Y", components.HoldingsGroupDepositCreate{
        Amount: components.DecimalCreate{},
        ClientTransferID: "ABC-123",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.HoldingsGroupDeposit != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    | Example                                                                                        |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |                                                                                                |
| `holdingsGroupID`                                                                              | *string*                                                                                       | :heavy_check_mark:                                                                             | The holdingsGroup id.                                                                          | 01H8FB90ZRRFWXB4XC2JPJ1D4Y                                                                     |
| `holdingsGroupDepositCreate`                                                                   | [components.HoldingsGroupDepositCreate](../../models/components/holdingsgroupdepositcreate.md) | :heavy_check_mark:                                                                             | N/A                                                                                            |                                                                                                |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |                                                                                                |

### Response

**[*operations.HoldingsGroupDepositsCreateHoldingsGroupDepositResponse](../../models/operations/holdingsgroupdepositscreateholdingsgroupdepositresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 403, 409      | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## GetHoldingsGroupDeposit

Gets an existing Holdings Group deposit

### Example Usage

<!-- UsageSnippet language="go" operationID="HoldingsGroupDeposits_GetHoldingsGroupDeposit" method="get" path="/transfers/v1/holdingsGroups/{holdingsGroup_id}/deposits/{deposit_id}" -->
```go
package main

import(
	"context"
	ascendsdkgo "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    s := ascendsdkgo.New(
        ascendsdkgo.WithSecurity(components.Security{
            APIKey: ascendsdkgo.String("ABCDEFGHIJ0123456789abcdefghij0123456789"),
            ServiceAccountCreds: &components.ServiceAccountCreds{
                PrivateKey: "-----BEGIN PRIVATE KEY--{OMITTED FOR BREVITY}",
                Name: "FinFirm",
                Organization: "correspondents/00000000-0000-0000-0000-000000000000",
                Type: "serviceAccount",
            },
        }),
    )

    res, err := s.HoldingsGroupTransfers.GetHoldingsGroupDeposit(ctx, "01H8FB90ZRRFWXB4XC2JPJ1D4Y", "20260430000001")
    if err != nil {
        log.Fatal(err)
    }
    if res.HoldingsGroupDeposit != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `holdingsGroupID`                                        | *string*                                                 | :heavy_check_mark:                                       | The holdingsGroup id.                                    | 01H8FB90ZRRFWXB4XC2JPJ1D4Y                               |
| `depositID`                                              | *string*                                                 | :heavy_check_mark:                                       | The deposit id.                                          | 20260430000001                                           |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.HoldingsGroupDepositsGetHoldingsGroupDepositResponse](../../models/operations/holdingsgroupdepositsgetholdingsgroupdepositresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 403, 404      | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## CancelHoldingsGroupDeposit

Cancels an existing Holdings Group deposit

### Example Usage

<!-- UsageSnippet language="go" operationID="HoldingsGroupDeposits_CancelHoldingsGroupDeposit" method="post" path="/transfers/v1/holdingsGroups/{holdingsGroup_id}/deposits/{deposit_id}:cancel" -->
```go
package main

import(
	"context"
	ascendsdkgo "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    s := ascendsdkgo.New(
        ascendsdkgo.WithSecurity(components.Security{
            APIKey: ascendsdkgo.String("ABCDEFGHIJ0123456789abcdefghij0123456789"),
            ServiceAccountCreds: &components.ServiceAccountCreds{
                PrivateKey: "-----BEGIN PRIVATE KEY--{OMITTED FOR BREVITY}",
                Name: "FinFirm",
                Organization: "correspondents/00000000-0000-0000-0000-000000000000",
                Type: "serviceAccount",
            },
        }),
    )

    res, err := s.HoldingsGroupTransfers.CancelHoldingsGroupDeposit(ctx, "01H8FB90ZRRFWXB4XC2JPJ1D4Y", "20260430000001", components.CancelHoldingsGroupDepositRequestCreate{
        Name: "holdingsGroups/01H8FB90ZRRFWXB4XC2JPJ1D4Y/deposits/20260430000001",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.HoldingsGroupDeposit != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                | Type                                                                                                                     | Required                                                                                                                 | Description                                                                                                              | Example                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                                    | :heavy_check_mark:                                                                                                       | The context to use for the request.                                                                                      |                                                                                                                          |
| `holdingsGroupID`                                                                                                        | *string*                                                                                                                 | :heavy_check_mark:                                                                                                       | The holdingsGroup id.                                                                                                    | 01H8FB90ZRRFWXB4XC2JPJ1D4Y                                                                                               |
| `depositID`                                                                                                              | *string*                                                                                                                 | :heavy_check_mark:                                                                                                       | The deposit id.                                                                                                          | 20260430000001                                                                                                           |
| `cancelHoldingsGroupDepositRequestCreate`                                                                                | [components.CancelHoldingsGroupDepositRequestCreate](../../models/components/cancelholdingsgroupdepositrequestcreate.md) | :heavy_check_mark:                                                                                                       | N/A                                                                                                                      |                                                                                                                          |
| `opts`                                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                                 | :heavy_minus_sign:                                                                                                       | The options for this request.                                                                                            |                                                                                                                          |

### Response

**[*operations.HoldingsGroupDepositsCancelHoldingsGroupDepositResponse](../../models/operations/holdingsgroupdepositscancelholdingsgroupdepositresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 403, 404      | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## CreateHoldingsGroupWithdrawal

Creates a Holdings Group withdrawal

### Example Usage

<!-- UsageSnippet language="go" operationID="HoldingsGroupWithdrawals_CreateHoldingsGroupWithdrawal" method="post" path="/transfers/v1/holdingsGroups/{holdingsGroup_id}/withdrawals" -->
```go
package main

import(
	"context"
	ascendsdkgo "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    s := ascendsdkgo.New(
        ascendsdkgo.WithSecurity(components.Security{
            APIKey: ascendsdkgo.String("ABCDEFGHIJ0123456789abcdefghij0123456789"),
            ServiceAccountCreds: &components.ServiceAccountCreds{
                PrivateKey: "-----BEGIN PRIVATE KEY--{OMITTED FOR BREVITY}",
                Name: "FinFirm",
                Organization: "correspondents/00000000-0000-0000-0000-000000000000",
                Type: "serviceAccount",
            },
        }),
    )

    res, err := s.HoldingsGroupTransfers.CreateHoldingsGroupWithdrawal(ctx, "01H8FB90ZRRFWXB4XC2JPJ1D4Y", components.HoldingsGroupWithdrawalCreate{
        ClientTransferID: "ABC-123",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.HoldingsGroupWithdrawal != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          | Example                                                                                              |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |                                                                                                      |
| `holdingsGroupID`                                                                                    | *string*                                                                                             | :heavy_check_mark:                                                                                   | The holdingsGroup id.                                                                                | 01H8FB90ZRRFWXB4XC2JPJ1D4Y                                                                           |
| `holdingsGroupWithdrawalCreate`                                                                      | [components.HoldingsGroupWithdrawalCreate](../../models/components/holdingsgroupwithdrawalcreate.md) | :heavy_check_mark:                                                                                   | N/A                                                                                                  |                                                                                                      |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |                                                                                                      |

### Response

**[*operations.HoldingsGroupWithdrawalsCreateHoldingsGroupWithdrawalResponse](../../models/operations/holdingsgroupwithdrawalscreateholdingsgroupwithdrawalresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 403, 409      | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## GetHoldingsGroupWithdrawal

Gets an existing Holdings Group withdrawal

### Example Usage

<!-- UsageSnippet language="go" operationID="HoldingsGroupWithdrawals_GetHoldingsGroupWithdrawal" method="get" path="/transfers/v1/holdingsGroups/{holdingsGroup_id}/withdrawals/{withdrawal_id}" -->
```go
package main

import(
	"context"
	ascendsdkgo "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    s := ascendsdkgo.New(
        ascendsdkgo.WithSecurity(components.Security{
            APIKey: ascendsdkgo.String("ABCDEFGHIJ0123456789abcdefghij0123456789"),
            ServiceAccountCreds: &components.ServiceAccountCreds{
                PrivateKey: "-----BEGIN PRIVATE KEY--{OMITTED FOR BREVITY}",
                Name: "FinFirm",
                Organization: "correspondents/00000000-0000-0000-0000-000000000000",
                Type: "serviceAccount",
            },
        }),
    )

    res, err := s.HoldingsGroupTransfers.GetHoldingsGroupWithdrawal(ctx, "01H8FB90ZRRFWXB4XC2JPJ1D4Y", "20260430000001")
    if err != nil {
        log.Fatal(err)
    }
    if res.HoldingsGroupWithdrawal != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `holdingsGroupID`                                        | *string*                                                 | :heavy_check_mark:                                       | The holdingsGroup id.                                    | 01H8FB90ZRRFWXB4XC2JPJ1D4Y                               |
| `withdrawalID`                                           | *string*                                                 | :heavy_check_mark:                                       | The withdrawal id.                                       | 20260430000001                                           |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.HoldingsGroupWithdrawalsGetHoldingsGroupWithdrawalResponse](../../models/operations/holdingsgroupwithdrawalsgetholdingsgroupwithdrawalresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 403, 404      | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## CancelHoldingsGroupWithdrawal

Cancels an existing Holdings Group withdrawal

### Example Usage

<!-- UsageSnippet language="go" operationID="HoldingsGroupWithdrawals_CancelHoldingsGroupWithdrawal" method="post" path="/transfers/v1/holdingsGroups/{holdingsGroup_id}/withdrawals/{withdrawal_id}:cancel" -->
```go
package main

import(
	"context"
	ascendsdkgo "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    s := ascendsdkgo.New(
        ascendsdkgo.WithSecurity(components.Security{
            APIKey: ascendsdkgo.String("ABCDEFGHIJ0123456789abcdefghij0123456789"),
            ServiceAccountCreds: &components.ServiceAccountCreds{
                PrivateKey: "-----BEGIN PRIVATE KEY--{OMITTED FOR BREVITY}",
                Name: "FinFirm",
                Organization: "correspondents/00000000-0000-0000-0000-000000000000",
                Type: "serviceAccount",
            },
        }),
    )

    res, err := s.HoldingsGroupTransfers.CancelHoldingsGroupWithdrawal(ctx, "01H8FB90ZRRFWXB4XC2JPJ1D4Y", "20260430000001", components.CancelHoldingsGroupWithdrawalRequestCreate{
        Name: "holdingsGroups/01H8FB90ZRRFWXB4XC2JPJ1D4Y/withdrawals/20260430000001",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.HoldingsGroupWithdrawal != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                      | Type                                                                                                                           | Required                                                                                                                       | Description                                                                                                                    | Example                                                                                                                        |
| ------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                                                          | :heavy_check_mark:                                                                                                             | The context to use for the request.                                                                                            |                                                                                                                                |
| `holdingsGroupID`                                                                                                              | *string*                                                                                                                       | :heavy_check_mark:                                                                                                             | The holdingsGroup id.                                                                                                          | 01H8FB90ZRRFWXB4XC2JPJ1D4Y                                                                                                     |
| `withdrawalID`                                                                                                                 | *string*                                                                                                                       | :heavy_check_mark:                                                                                                             | The withdrawal id.                                                                                                             | 20260430000001                                                                                                                 |
| `cancelHoldingsGroupWithdrawalRequestCreate`                                                                                   | [components.CancelHoldingsGroupWithdrawalRequestCreate](../../models/components/cancelholdingsgroupwithdrawalrequestcreate.md) | :heavy_check_mark:                                                                                                             | N/A                                                                                                                            |                                                                                                                                |
| `opts`                                                                                                                         | [][operations.Option](../../models/operations/option.md)                                                                       | :heavy_minus_sign:                                                                                                             | The options for this request.                                                                                                  |                                                                                                                                |

### Response

**[*operations.HoldingsGroupWithdrawalsCancelHoldingsGroupWithdrawalResponse](../../models/operations/holdingsgroupwithdrawalscancelholdingsgroupwithdrawalresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 403, 404      | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## LocateHoldingsGroupReport

Returns a signed link pointing to a recon report file for a specific Holdings Group batch. Exactly one of `batch_id` or `process_date` must be set; a request with neither is rejected with INVALID_ARGUMENT. There is no unfiltered "most recent report" lookup.

### Example Usage

<!-- UsageSnippet language="go" operationID="HoldingsGroupReconReports_LocateHoldingsGroupReport" method="get" path="/transfers/v1/correspondents/{correspondent_id}/holdingsGroupReconReports:locate" -->
```go
package main

import(
	"context"
	ascendsdkgo "github.com/afs-public/ascend-sdk-go"
	"github.com/afs-public/ascend-sdk-go/models/components"
	"github.com/afs-public/ascend-sdk-go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := ascendsdkgo.New(
        ascendsdkgo.WithSecurity(components.Security{
            APIKey: ascendsdkgo.String("ABCDEFGHIJ0123456789abcdefghij0123456789"),
            ServiceAccountCreds: &components.ServiceAccountCreds{
                PrivateKey: "-----BEGIN PRIVATE KEY--{OMITTED FOR BREVITY}",
                Name: "FinFirm",
                Organization: "correspondents/00000000-0000-0000-0000-000000000000",
                Type: "serviceAccount",
            },
        }),
    )

    res, err := s.HoldingsGroupTransfers.LocateHoldingsGroupReport(ctx, operations.HoldingsGroupReconReportsLocateHoldingsGroupReportRequest{
        CorrespondentID: "01H8MCDXH4HYJJAV921BDKCC83",
        BatchID: ascendsdkgo.String("26120.096.sl001.001"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.LocateHoldingsGroupReportResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                    | Type                                                                                                                                                         | Required                                                                                                                                                     | Description                                                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                                        | :heavy_check_mark:                                                                                                                                           | The context to use for the request.                                                                                                                          |
| `request`                                                                                                                                                    | [operations.HoldingsGroupReconReportsLocateHoldingsGroupReportRequest](../../models/operations/holdingsgroupreconreportslocateholdingsgroupreportrequest.md) | :heavy_check_mark:                                                                                                                                           | The request object to use for the request.                                                                                                                   |
| `opts`                                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                                     | :heavy_minus_sign:                                                                                                                                           | The options for this request.                                                                                                                                |

### Response

**[*operations.HoldingsGroupReconReportsLocateHoldingsGroupReportResponse](../../models/operations/holdingsgroupreconreportslocateholdingsgroupreportresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 403, 404      | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |