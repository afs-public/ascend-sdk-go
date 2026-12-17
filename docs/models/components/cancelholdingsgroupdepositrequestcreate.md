# CancelHoldingsGroupDepositRequestCreate

Request to cancel an existing Holdings Group deposit


## Fields

| Field                                                                                      | Type                                                                                       | Required                                                                                   | Description                                                                                | Example                                                                                    |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `Name`                                                                                     | *string*                                                                                   | :heavy_check_mark:                                                                         | Full name of the Holdings Group deposit resource, which contains account id and deposit id | holdingsGroups/01H8FB90ZRRFWXB4XC2JPJ1D4Y/deposits/20260430000001                          |
| `Reason`                                                                                   | **string*                                                                                  | :heavy_minus_sign:                                                                         | Reason why the Holdings Group deposit is being canceled                                    | User Request                                                                               |