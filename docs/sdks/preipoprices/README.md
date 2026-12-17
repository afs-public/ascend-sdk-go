# PreIPOPrices
(*PreIPOPrices*)

## Overview

### Available Operations

* [ListPreIpoCompanyPrices](#listpreipocompanyprices) - List Pre IPO Company Prices
* [GetPreIpoCompanyPrice](#getpreipocompanyprice) - Get Pre IPO Company Price

## ListPreIpoCompanyPrices

Lists all price records.

 Returns a paginated list of price records with optional filtering.

### Example Usage

<!-- UsageSnippet language="go" operationID="PreIpoCompanyPrices_ListPreIpoCompanyPrices" method="get" path="/trading/v1/preIpoCompanies/{preIpoCompany_id}/prices" -->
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

    res, err := s.PreIPOPrices.ListPreIpoCompanyPrices(ctx, "770e8400-e29b-41d4-a716-446655440002", ascendsdkgo.Int(50), ascendsdkgo.String("ChQKEjM0NTY3ODkwMTIzNDU2Nzg5MA=="), ascendsdkgo.String("date >= \"2024-01-01\" && date <= \"2024-12-31\""))
    if err != nil {
        log.Fatal(err)
    }
    if res.ListPreIpoCompanyPricesResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                                                                | Type                                                                                                                                                                                                                                                                                                                     | Required                                                                                                                                                                                                                                                                                                                 | Description                                                                                                                                                                                                                                                                                                              | Example                                                                                                                                                                                                                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                                                                                                                                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                                                                    | :heavy_check_mark:                                                                                                                                                                                                                                                                                                       | The context to use for the request.                                                                                                                                                                                                                                                                                      |                                                                                                                                                                                                                                                                                                                          |
| `preIpoCompanyID`                                                                                                                                                                                                                                                                                                        | *string*                                                                                                                                                                                                                                                                                                                 | :heavy_check_mark:                                                                                                                                                                                                                                                                                                       | The preIpoCompany id.                                                                                                                                                                                                                                                                                                    | 770e8400-e29b-41d4-a716-446655440002                                                                                                                                                                                                                                                                                     |
| `pageSize`                                                                                                                                                                                                                                                                                                               | **int*                                                                                                                                                                                                                                                                                                                   | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                       | The maximum number of price records to return. The service may return fewer than this value. If unspecified, at most 100 records will be returned. The maximum value is 1000; values above 1000 will be coerced to 1000.                                                                                                 | 50                                                                                                                                                                                                                                                                                                                       |
| `pageToken`                                                                                                                                                                                                                                                                                                              | **string*                                                                                                                                                                                                                                                                                                                | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                       | A page token, received from a previous `ListPreIpoCompanyPricesRequest` call. Provide this to retrieve the subsequent page. When paginating, all other parameters provided to `ListPreIpoCompanyPricesRequest` must match the call that provided the page token.                                                         | ChQKEjM0NTY3ODkwMTIzNDU2Nzg5MA==                                                                                                                                                                                                                                                                                         |
| `filter`                                                                                                                                                                                                                                                                                                                 | **string*                                                                                                                                                                                                                                                                                                                | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                       | A CEL string to filter results. Supports filtering by:<br/> - date: Minimum date filter (YYYY-MM-DD)<br/> - date: Maximum date filter (YYYY-MM-DD)<br/><br/> Supports CEL operators: &&, <=, =><br/><br/> See the [CEL Search](https://developer.apexclearing.com/apex-fintech-solutions/docs/cel-search) guide for syntax details and examples. | date >= "2024-01-01" && date <= "2024-12-31"                                                                                                                                                                                                                                                                             |
| `opts`                                                                                                                                                                                                                                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                       | The options for this request.                                                                                                                                                                                                                                                                                            |                                                                                                                                                                                                                                                                                                                          |

### Response

**[*operations.PreIpoCompanyPricesListPreIpoCompanyPricesResponse](../../models/operations/preipocompanypriceslistpreipocompanypricesresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 401, 403, 404 | application/json   |
| sdkerrors.Status   | 500                | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |

## GetPreIpoCompanyPrice

Gets price by resource name.

 Returns a single price record for the specified resource name.

### Example Usage

<!-- UsageSnippet language="go" operationID="PreIpoCompanyPrices_GetPreIpoCompanyPrice" method="get" path="/trading/v1/preIpoCompanies/{preIpoCompany_id}/prices/{price_id}" -->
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

    res, err := s.PreIPOPrices.GetPreIpoCompanyPrice(ctx, "770e8400-e29b-41d4-a716-446655440002", "550e8400-e29b-41d4-a716-446655440000")
    if err != nil {
        log.Fatal(err)
    }
    if res.PreIpoCompanyPrice != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              | Example                                                  |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |                                                          |
| `preIpoCompanyID`                                        | *string*                                                 | :heavy_check_mark:                                       | The preIpoCompany id.                                    | 770e8400-e29b-41d4-a716-446655440002                     |
| `priceID`                                                | *string*                                                 | :heavy_check_mark:                                       | The price id.                                            | 550e8400-e29b-41d4-a716-446655440000                     |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |                                                          |

### Response

**[*operations.PreIpoCompanyPricesGetPreIpoCompanyPriceResponse](../../models/operations/preipocompanypricesgetpreipocompanypriceresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| sdkerrors.Status   | 400, 401, 403, 404 | application/json   |
| sdkerrors.Status   | 500                | application/json   |
| sdkerrors.SDKError | 4XX, 5XX           | \*/\*              |