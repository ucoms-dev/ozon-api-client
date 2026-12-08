# Seller API SDK update — 2026-12-08

Base: `b91ab88` (SDK v1.21.0). The official Seller API Swagger was captured
through Brave on 2026-12-08 at 15:44 UTC from `https://docs.ozon.ru/api/seller/swagger.json`
(3,903,412 bytes, SHA-256 `c747b87fbfdf1022f2631c47ed166c9d3e2bc3abdf7fe3b83fad4002733fc60d`).
The normalized route inventory is `ozon/testdata/seller-2026-12-08/operations.json`.
`TestCurrentSwaggerDeprecatedRoutesAreDocumentedInSDK` fails when a route that
Ozon marks deprecated has no `Deprecated:` paragraph in the SDK.

## Changes since 2026-10-06 in the Swagger

- Operations: 482 → 500. Added 19, removed 1 (`GET /v1/cargoes-label/file/{file_guid}`).
- Newly deprecated: 11 routes, 7 of them used by SDK methods.

## SDK changes

New methods (each replaces a deprecated route):

| Method | Route | Replaces | Ozon shutdown |
|---|---|---|---|
| `Certificates().ListProductsForCertificateV2` | `POST /v2/product/certificate/products/list` | `ListProductsForCertificate` | 2026-12-12 |
| `Analytics().Stocks` | `POST /v1/analytics/stocks` | `GetStocksOnWarehouses` | 2026-12-28 |
| `FBS().CreatePackageLabelTaskV3` | `POST /v3/posting/fbs/package-label/create` | `CreateTaskForGeneratingLabel` | 2026-11-02 (already off) |
| `FBS().GetPackageLabelV2` | `POST /v2/posting/fbs/package-label/get` | `GetLabeling` | 2026-11-02 (already off) |
| `Finance().ListRealizationReports` | `POST /v1/report/finance/realization/list` | `ReportOnSoldProducts` | 2027-01-17 |
| `Finance().CreateRealizationReportByNumber` | `POST /v1/report/finance/realization/number/create` | `ReportOnSoldProducts` | 2027-01-17 |
| `Finance().CreatePostingRealizationReportByNumber` | `POST /v1/report/finance/realization/number/posting/create` | per-posting report | — |
| `Finance().Balance` | `POST /v1/finance/balance` | `Reports().GetFinancial` | 2027-02-03 |

`SetShippingDate` (`/v1/posting/cutoff/set`, off on 2026-12-20) has no replacement in the documentation.

Migration notes:

- Certificate products v2 pages by SKU (`last_id` = last `products.sku`), returns
  `total` instead of `count`, `status` instead of `product_status_code`, and no
  `product_id`. Resolve product IDs through `/v3/product/info/list` if needed.
- `Analytics().Stocks` takes int64 identifiers as decimal strings, as the schema defines them.

## Not covered

284 Swagger operations remain without SDK methods (see the audit report). The
new groups since October — GTIN marking, characteristic mismatches, first-review
collection, return boxes by barcode, order pickup code and shipment plan
compliance — are not used by the CRM and were not added.
