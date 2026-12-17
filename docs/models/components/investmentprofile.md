# InvestmentProfile

The account's goals and customer's financial profile, used to assess customer fitness and is required by FINRA. Only populated when this information was provided to Apex; if you are the BD, you hold this data yourself and it will not appear here.


## Fields

| Field                                                                     | Type                                                                      | Required                                                                  | Description                                                               | Example                                                                   |
| ------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `AccountGoals`                                                            | [*components.AccountGoals](../../models/components/accountgoals.md)       | :heavy_minus_sign:                                                        | Account goals.                                                            |                                                                           |
| `CustomerProfile`                                                         | [*components.CustomerProfile](../../models/components/customerprofile.md) | :heavy_minus_sign:                                                        | Customer profile.                                                         |                                                                           |
| `InvestmentProfileID`                                                     | **string*                                                                 | :heavy_minus_sign:                                                        | The investment profile ID (generated internally).                         | 8a111faf-2923-44e4-9e1b-59328e72467b                                      |