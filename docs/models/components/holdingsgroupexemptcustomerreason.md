# HoldingsGroupExemptCustomerReason

**Field Dependencies:**

Exempt entities must set `exempt_verifying_beneficial_owners` to `true` and provide an `exempt_customer_reason` on the owner record.

Required if `exempt_verifying_beneficial_owners` is `true`.

Otherwise, must be empty.


## Values

| Name                                                                              | Value                                                                             |
| --------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| `HoldingsGroupExemptCustomerReasonExemptReasonUnspecified`                        | EXEMPT_REASON_UNSPECIFIED                                                         |
| `HoldingsGroupExemptCustomerReasonRegulatedFinancialInstitution`                  | REGULATED_FINANCIAL_INSTITUTION                                                   |
| `HoldingsGroupExemptCustomerReasonDepartmentOrAgencyOfFederalStateOrSubdivision`  | DEPARTMENT_OR_AGENCY_OF_FEDERAL_STATE_OR_SUBDIVISION                              |
| `HoldingsGroupExemptCustomerReasonNonBankListedEntity`                            | NON_BANK_LISTED_ENTITY                                                            |
| `HoldingsGroupExemptCustomerReasonSection12SecuritiesExchangeAct1934Or15D`        | SECTION_12_SECURITIES_EXCHANGE_ACT_1934_OR_15D                                    |
| `HoldingsGroupExemptCustomerReasonSection3InvestmentCompanyAct1940`               | SECTION_3_INVESTMENT_COMPANY_ACT_1940                                             |
| `HoldingsGroupExemptCustomerReasonSection202AInvestmentAdvisorsAct1940`           | SECTION_202A_INVESTMENT_ADVISORS_ACT_1940                                         |
| `HoldingsGroupExemptCustomerReasonSection3SecuritiesExchangeAct1934Section6Or17A` | SECTION_3_SECURITIES_EXCHANGE_ACT_1934_SECTION_6_OR_17A                           |
| `HoldingsGroupExemptCustomerReasonAnyOtherSecuritiesExchangeAct1934`              | ANY_OTHER_SECURITIES_EXCHANGE_ACT_1934                                            |
| `HoldingsGroupExemptCustomerReasonCommodityFuturesTradingCommissionRegistered`    | COMMODITY_FUTURES_TRADING_COMMISSION_REGISTERED                                   |
| `HoldingsGroupExemptCustomerReasonPublicAccountingFirmSection102SarbanesOxley`    | PUBLIC_ACCOUNTING_FIRM_SECTION_102_SARBANES_OXLEY                                 |
| `HoldingsGroupExemptCustomerReasonStateRegulatedInsuranceCompany`                 | STATE_REGULATED_INSURANCE_COMPANY                                                 |