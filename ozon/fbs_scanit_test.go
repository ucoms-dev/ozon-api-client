package ozon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func scanitServer(t *testing.T, path, body string) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			t.Errorf("path = %q, want %q", r.URL.Path, path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return NewClient(WithURI(server.URL))
}

const scanitPostingsBody = `{"cursor":"","has_next":false,"postings":[{"posting_number":"0103874104-0526-1","status":"awaiting_deliver","barcodes":{"upper_barcode":"451796685493000","lower_barcode":"451796685493000"},"scanit":"ii50472044859"}]}`

func TestGetFBSShipmentsListV4CurrentDecodesScanit(t *testing.T) {
	t.Parallel()
	client := scanitServer(t, "/v4/posting/fbs/list", scanitPostingsBody)

	resp, err := client.FBS().GetFBSShipmentsListV4Current(context.Background(), &GetFBSShipmentsListV4Params{Limit: 1})
	if err != nil {
		t.Fatalf("GetFBSShipmentsListV4Current: %v", err)
	}
	if len(resp.Postings) != 1 || resp.Postings[0].Scanit != "ii50472044859" {
		t.Fatalf("scanit = %+v, want ii50472044859", resp.Postings)
	}
}

func TestGetFBSShipmentsListV4KeepsScanitInLegacyModel(t *testing.T) {
	t.Parallel()
	client := scanitServer(t, "/v4/posting/fbs/list", scanitPostingsBody)

	resp, err := client.FBS().GetFBSShipmentsListV4(context.Background(), &GetFBSShipmentsListV4Params{Limit: 1})
	if err != nil {
		t.Fatalf("GetFBSShipmentsListV4: %v", err)
	}
	if len(resp.Postings) != 1 || resp.Postings[0].Scanit != "ii50472044859" {
		t.Fatalf("scanit = %+v, want ii50472044859", resp.Postings)
	}
}

func TestListUnprocessedShipmentsV4CurrentDecodesScanit(t *testing.T) {
	t.Parallel()
	client := scanitServer(t, "/v4/posting/fbs/unfulfilled/list", scanitPostingsBody)

	resp, err := client.FBS().ListUnprocessedShipmentsV4Current(context.Background(), &ListUnprocessedShipmentsV4Params{Limit: 1})
	if err != nil {
		t.Fatalf("ListUnprocessedShipmentsV4Current: %v", err)
	}
	if len(resp.Postings) != 1 || resp.Postings[0].Scanit != "ii50472044859" {
		t.Fatalf("scanit = %+v, want ii50472044859", resp.Postings)
	}
}

func TestGetShipmentDataByIdentifierDecodesScanit(t *testing.T) {
	t.Parallel()
	client := scanitServer(t, "/v3/posting/fbs/get", `{"result":{"posting_number":"0103874104-0526-1","scanit":"ii50472044859"}}`)

	resp, err := client.FBS().GetShipmentDataByIdentifier(context.Background(), &GetShipmentDataByIdentifierParams{PostingNumber: "0103874104-0526-1"})
	if err != nil {
		t.Fatalf("GetShipmentDataByIdentifier: %v", err)
	}
	if resp.Result.Scanit != "ii50472044859" {
		t.Fatalf("scanit = %q, want ii50472044859", resp.Result.Scanit)
	}
}

func TestListShipmentInCertificateDecodesScanitAndBLRTraceable(t *testing.T) {
	t.Parallel()
	client := scanitServer(t, "/v2/posting/fbs/act/get-postings", `{"result":[{"id":1,"posting_number":"0103874104-0526-1","scanit":"ii50472044859","is_blr_traceable":true}]}`)

	resp, err := client.FBS().ListShipmentInCertificate(context.Background(), &ListShipmentInCertificateParams{Id: 1})
	if err != nil {
		t.Fatalf("ListShipmentInCertificate: %v", err)
	}
	if len(resp.Result) != 1 || resp.Result[0].Scanit != "ii50472044859" || !resp.Result[0].IsBLRTraceable {
		t.Fatalf("result = %+v, want scanit ii50472044859 and is_blr_traceable", resp.Result)
	}
}
