# IndicationOfInterests
(*IndicationOfInterests*)

## Overview

### Available Operations

* [CreateIndicationOfInterest](#createindicationofinterest) - Create Indication of Interest
* [ListIndicationOfInterests](#listindicationofinterests) - List Indication of Interests
* [GetIndicationOfInterest](#getindicationofinterest) - Get Indication of Interest
* [UpdateIndicationOfInterest](#updateindicationofinterest) - Update Indication of Interest
* [DeleteIndicationOfInterest](#deleteindicationofinterest) - Delete Indication of Interest

## CreateIndicationOfInterest

Creates an Indication of Interest.

### Example Usage

<!-- UsageSnippet language="go" operationID="IndicationOfInterests_CreateIndicationOfInterest" method="post" path="/trading/v1/accounts/{account_id}/indicationOfInterests" -->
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

    res, err := s.IndicationOfInterests.CreateIndicationOfInterest(ctx, "01JR8YQT40WAQT8S95ZQGS1QN0", components.IndicationOfInterestCreate{
        Amount: components.DecimalCreate{},
        CompanyID: "3fa85f64-5717-4562-b3fc-2c963f66afa6",
        OfferingType: components.OfferingTypePreIpoCompany,
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.IndicationOfInterest != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    | Example                                                                                        |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |                                                                                                |
| `accountID`                                                                                    | *string*                                                                                       | :heavy_check_mark:                                                                             | The account id.                                                                                | 01JR8YQT40WAQT8S95ZQGS1QN0                                                                     |
| `indicationOfInterestCreate`                                                                   | [components.IndicationOfInterestCreate](../../models/components/indicationofinterestcreate.md) | :heavy_check_mark:                                                                             | N/A                                                                                            |                                                                                                |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |                                                                                                |

### Response

**[*operations.IndicationOfInterestsCreateIndicationOfInterestResponse](../../models/operations/indicationofinterestscreateindicationofinterestresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 401, 403, 409 | application/json   |
| sdkerrors.Status   | 500                | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## ListIndicationOfInterests

Lists Indication of Interests.

### Example Usage

<!-- UsageSnippet language="go" operationID="IndicationOfInterests_ListIndicationOfInterests" method="get" path="/trading/v1/accounts/{account_id}/indicationOfInterests" -->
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

    res, err := s.IndicationOfInterests.ListIndicationOfInterests(ctx, "01JR8YQT40WAQT8S95ZQGS1QN0", ascendsdkgo.Int(50), ascendsdkgo.String("eyJzaXplIjoxMCwib2Zmc2V0IjoxMDAsInBhcmVudElkIjoicGFyZW50SWQifQ=="))
    if err != nil {
        log.Fatal(err)
    }
    if res.ListIndicationOfInterestsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                            | Type                                                                                                                                                                                                                                                                 | Required                                                                                                                                                                                                                                                             | Description                                                                                                                                                                                                                                                          | Example                                                                                                                                                                                                                                                              |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                | :heavy_check_mark:                                                                                                                                                                                                                                                   | The context to use for the request.                                                                                                                                                                                                                                  |                                                                                                                                                                                                                                                                      |
| `accountID`                                                                                                                                                                                                                                                          | *string*                                                                                                                                                                                                                                                             | :heavy_check_mark:                                                                                                                                                                                                                                                   | The account id.                                                                                                                                                                                                                                                      | 01JR8YQT40WAQT8S95ZQGS1QN0                                                                                                                                                                                                                                           |
| `pageSize`                                                                                                                                                                                                                                                           | **int*                                                                                                                                                                                                                                                               | :heavy_minus_sign:                                                                                                                                                                                                                                                   | The maximum number of Indication of Interests to return. The service may return fewer than this value. If unspecified, at most 100 Indication of Interests will be returned. The maximum value is 100; values above 100 will be coerced to 100.                      | 50                                                                                                                                                                                                                                                                   |
| `pageToken`                                                                                                                                                                                                                                                          | **string*                                                                                                                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                                                                                                   | A page token, received from a previous `ListIndicationOfInterestsRequest` call. Provide this to retrieve the subsequent page. When paginating, all other parameters provided to `ListIndicationOfInterestsRequest` must match the call that provided the page token. | eyJzaXplIjoxMCwib2Zmc2V0IjoxMDAsInBhcmVudElkIjoicGFyZW50SWQifQ==                                                                                                                                                                                                     |
| `opts`                                                                                                                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                             | :heavy_minus_sign:                                                                                                                                                                                                                                                   | The options for this request.                                                                                                                                                                                                                                        |                                                                                                                                                                                                                                                                      |

### Response

**[*operations.IndicationOfInterestsListIndicationOfInterestsResponse](../../models/operations/indicationofinterestslistindicationofinterestsresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 401, 403      | application/json   |
| sdkerrors.Status   | 500                | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## GetIndicationOfInterest

Gets an Indication of Interest.

### Example Usage

<!-- UsageSnippet language="go" operationID="IndicationOfInterests_GetIndicationOfInterest" method="get" path="/trading/v1/accounts/{account_id}/indicationOfInterests/{indicationOfInterest_id}" -->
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

    res, err := s.IndicationOfInterests.GetIndicationOfInterest(ctx, "01JR8YQT40WAQT8S95ZQGS1QN0", "3fa85f64-5717-4562-b3fc-2c963f66afa6")
    if err != nil {
        log.Fatal(err)
    }
    if res.IndicationOfInterest != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `accountID`                                              | *string*                                                 | :heavy_check_mark:                                       | The account id.                                          | 01JR8YQT40WAQT8S95ZQGS1QN0                               |
| `indicationOfInterestID`                                 | *string*                                                 | :heavy_check_mark:                                       | The indicationOfInterest id.                             | 3fa85f64-5717-4562-b3fc-2c963f66afa6                     |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.IndicationOfInterestsGetIndicationOfInterestResponse](../../models/operations/indicationofinterestsgetindicationofinterestresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 401, 403, 404 | application/json   |
| sdkerrors.Status   | 500                | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## UpdateIndicationOfInterest

Updates an Indication of Interest.

### Example Usage

<!-- UsageSnippet language="go" operationID="IndicationOfInterests_UpdateIndicationOfInterest" method="patch" path="/trading/v1/accounts/{account_id}/indicationOfInterests/{indicationOfInterest_id}" -->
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

    res, err := s.IndicationOfInterests.UpdateIndicationOfInterest(ctx, "01JR8YQT40WAQT8S95ZQGS1QN0", "3fa85f64-5717-4562-b3fc-2c963f66afa6", components.IndicationOfInterestUpdate{}, ascendsdkgo.String("[object Object]"))
    if err != nil {
        log.Fatal(err)
    }
    if res.IndicationOfInterest != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    | Example                                                                                        |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |                                                                                                |
| `accountID`                                                                                    | *string*                                                                                       | :heavy_check_mark:                                                                             | The account id.                                                                                | 01JR8YQT40WAQT8S95ZQGS1QN0                                                                     |
| `indicationOfInterestID`                                                                       | *string*                                                                                       | :heavy_check_mark:                                                                             | The indicationOfInterest id.                                                                   | 3fa85f64-5717-4562-b3fc-2c963f66afa6                                                           |
| `indicationOfInterestUpdate`                                                                   | [components.IndicationOfInterestUpdate](../../models/components/indicationofinterestupdate.md) | :heavy_check_mark:                                                                             | N/A                                                                                            |                                                                                                |
| `updateMask`                                                                                   | **string*                                                                                      | :heavy_minus_sign:                                                                             | The list of fields to update. The only updatable field is `amount`.                            | {<br/>"update_mask": "amount"<br/>}                                                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |                                                                                                |

### Response

**[*operations.IndicationOfInterestsUpdateIndicationOfInterestResponse](../../models/operations/indicationofinterestsupdateindicationofinterestresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 401, 403, 404 | application/json   |
| sdkerrors.Status   | 500                | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## DeleteIndicationOfInterest

Deletes an Indication of Interest.

### Example Usage

<!-- UsageSnippet language="go" operationID="IndicationOfInterests_DeleteIndicationOfInterest" method="delete" path="/trading/v1/accounts/{account_id}/indicationOfInterests/{indicationOfInterest_id}" -->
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

    res, err := s.IndicationOfInterests.DeleteIndicationOfInterest(ctx, "01JR8YQT40WAQT8S95ZQGS1QN0", "3fa85f64-5717-4562-b3fc-2c963f66afa6")
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `accountID`                                              | *string*                                                 | :heavy_check_mark:                                       | The account id.                                          | 01JR8YQT40WAQT8S95ZQGS1QN0                               |
| `indicationOfInterestID`                                 | *string*                                                 | :heavy_check_mark:                                       | The indicationOfInterest id.                             | 3fa85f64-5717-4562-b3fc-2c963f66afa6                     |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.IndicationOfInterestsDeleteIndicationOfInterestResponse](../../models/operations/indicationofinterestsdeleteindicationofinterestresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 401, 403, 404 | application/json   |
| sdkerrors.Status   | 500                | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |