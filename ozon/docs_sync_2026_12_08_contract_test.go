package ozon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func docsSyncClient(t *testing.T, path, wantBody, response string) *Client {
	t.Helper()
	server := httptest.NewServer(requestContractHandler(t, http.MethodPost, path, wantBody, response))
	t.Cleanup(server.Close)
	return NewClient(WithURI(server.URL))
}

func TestListProductsForCertificateV2Contract(t *testing.T) {
	t.Parallel()
	c := docsSyncClient(t, "/v2/product/certificate/products/list",
		`{"certificate_id":42,"filter":{"status":"approved"},"last_id":9007199254740993,"limit":1000}`,
		`{"products":[{"image":"https://cdn/x.jpg","name":"PC","offer_id":"PC-A","sku":9007199254740995,"status":"approved"}],"total":3}`)
	resp, err := c.Certificates().ListProductsForCertificateV2(context.Background(), &ListProductsForCertificateV2Params{
		CertificateId: 42, Filter: &ListProductsForCertificateV2Filter{Status: "approved"}, LastId: 9007199254740993, Limit: 1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Total != 3 || len(resp.Products) != 1 {
		t.Fatalf("response=%+v", resp)
	}
	p := resp.Products[0]
	if p.SKU != 9007199254740995 || p.OfferId != "PC-A" || p.Status != "approved" || p.Name != "PC" || p.Image != "https://cdn/x.jpg" {
		t.Fatalf("product=%+v", p)
	}
}

func TestAnalyticsStocksContract(t *testing.T) {
	t.Parallel()
	c := docsSyncClient(t, "/v1/analytics/stocks",
		`{"cluster_ids":["4"],"skus":["9007199254740995"],"turnover_grades":["DEFICIT"],"unmarked_stocks_only":true}`,
		`{"items":[{"ads":1.5,"available_stock_count":7,"cluster_id":4,"cluster_name":"Москва","item_tags":["NOVEL"],"name":"PC","offer_id":"PC-A","placement_zone":["SORT"],"sku":9007199254740995,"turnover_grade":"DEFICIT","transit_stock_count":2,"warehouse_id":15,"warehouse_name":"Хоругвино"}]}`)
	resp, err := c.Analytics().Stocks(context.Background(), &AnalyticsStocksParams{
		ClusterIds: []string{"4"}, SKUs: []string{"9007199254740995"}, TurnoverGrades: []string{"DEFICIT"}, UnmarkedStocksOnly: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 1 {
		t.Fatalf("response=%+v", resp)
	}
	it := resp.Items[0]
	if it.SKU != 9007199254740995 || it.OfferId != "PC-A" || it.AvailableStockCount != 7 || it.TransitStockCount != 2 || it.ClusterId != 4 || it.WarehouseId != 15 || it.ADS != 1.5 || it.TurnoverGrade != "DEFICIT" || len(it.ItemTags) != 1 || len(it.PlacementZone) != 1 {
		t.Fatalf("item=%+v", it)
	}
}

func TestFBSPackageLabelV3Contracts(t *testing.T) {
	t.Parallel()
	c := docsSyncClient(t, "/v3/posting/fbs/package-label/create", `{"posting_numbers":["1-1-1"]}`,
		`{"tasks":[{"task_id":9007199254740993,"task_type":"small_label"}]}`)
	created, err := c.FBS().CreatePackageLabelTaskV3(context.Background(), &CreatePackageLabelTaskV3Params{PostingNumbers: []string{"1-1-1"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(created.Tasks) != 1 || created.Tasks[0].TaskId != 9007199254740993 || created.Tasks[0].TaskType != "small_label" {
		t.Fatalf("created=%+v", created)
	}

	c = docsSyncClient(t, "/v2/posting/fbs/package-label/get", `{"task_id":9007199254740993}`,
		`{"error":{"code":"","message":""},"file_url":"https://cdn/labels.pdf","status":{"code":"completed","postings_count":2,"printed_postings_count":1,"unprinted_postings":[{"message":"cancelled","posting_number":"1-1-2"}]}}`)
	got, err := c.FBS().GetPackageLabelV2(context.Background(), &GetPackageLabelV2Params{TaskId: 9007199254740993})
	if err != nil {
		t.Fatal(err)
	}
	if got.FileURL != "https://cdn/labels.pdf" || got.Status.Code != "completed" || got.Status.PostingsCount != 2 || got.Status.PrintedPostingsCount != 1 || len(got.Status.UnprintedPostings) != 1 || got.Status.UnprintedPostings[0].PostingNumber != "1-1-2" {
		t.Fatalf("label=%+v", got)
	}
}

func TestFinanceBalanceContract(t *testing.T) {
	t.Parallel()
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	c := docsSyncClient(t, "/v1/finance/balance", `{"date_from":"2026-11-01T00:00:00Z","date_to":"2026-11-30T00:00:00Z"}`,
		`{"cashflows":{"sales":{"amount":{"currency_code":"RUB","value":1000.5},"amount_details":{"partner_programs":{"currency_code":"RUB","value":1},"points_for_discounts":"5","revenue":{"currency_code":"RUB","value":999.5}},"fee":{"currency_code":"RUB","value":-100}},"returns":{"amount":{"currency_code":"RUB","value":-10}},"services":[{"amount":{"currency_code":"RUB","value":-20},"name":"logistics"}]},"total":{"accrued":{"currency_code":"RUB","value":870.5},"closing_balance":{"currency_code":"RUB","value":5000},"opening_balance":{"currency_code":"RUB","value":4129.5},"payments":[{"currency_code":"RUB","value":-1}]}}`)
	resp, err := c.Finance().Balance(context.Background(), &FinanceBalanceParams{DateFrom: from, DateTo: to})
	if err != nil {
		t.Fatal(err)
	}
	cf, total := resp.Cashflows, resp.Total
	if cf.Sales.Amount.Value != 1000.5 || cf.Sales.Amount.CurrencyCode != "RUB" || cf.Sales.AmountDetails.PointsForDiscounts != "5" || cf.Sales.AmountDetails.Revenue.Value != 999.5 || cf.Sales.Fee.Value != -100 || cf.Returns.Amount.Value != -10 || len(cf.Services) != 1 || cf.Services[0].Name != "logistics" {
		t.Fatalf("cashflows=%+v", cf)
	}
	if total.Accrued.Value != 870.5 || total.ClosingBalance.Value != 5000 || total.OpeningBalance.Value != 4129.5 || len(total.Payments) != 1 {
		t.Fatalf("total=%+v", total)
	}
}

func TestFinanceRealizationReportByNumberContracts(t *testing.T) {
	t.Parallel()
	c := docsSyncClient(t, "/v1/report/finance/realization/list", `{"from":"2026-10","to":"2026-11"}`,
		`{"reports":[{"from":"2026-10-01","number":"R-1","to":"2026-10-31"}]}`)
	list, err := c.Finance().ListRealizationReports(context.Background(), &ListRealizationReportsParams{From: "2026-10", To: "2026-11"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Reports) != 1 || list.Reports[0].Number != "R-1" || list.Reports[0].From != "2026-10-01" || list.Reports[0].To != "2026-10-31" {
		t.Fatalf("list=%+v", list)
	}
	for path, create := range map[string]func(*Client) (*CreateRealizationReportByNumberResponse, error){
		"/v1/report/finance/realization/number/create": func(c *Client) (*CreateRealizationReportByNumberResponse, error) {
			return c.Finance().CreateRealizationReportByNumber(context.Background(), &CreateRealizationReportByNumberParams{Number: "R-1"})
		},
		"/v1/report/finance/realization/number/posting/create": func(c *Client) (*CreateRealizationReportByNumberResponse, error) {
			return c.Finance().CreatePostingRealizationReportByNumber(context.Background(), &CreateRealizationReportByNumberParams{Number: "R-1"})
		},
	} {
		resp, err := create(docsSyncClient(t, path, `{"number":"R-1"}`, `{"code":"report-code"}`))
		if err != nil || resp.Code != "report-code" {
			t.Fatalf("%s resp=%+v err=%v", path, resp, err)
		}
	}
}
