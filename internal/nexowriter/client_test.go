package nexowriter

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func strPtr(s string) *string               { return &s }
func int64Ptr(v int64) *int64               { return &v }
func decPtr(s string) *decimal.Decimal      { d := decimal.RequireFromString(s); return &d }

func TestValidateToken(t *testing.T) {
	valid := []string{"mrp-mp-12345", "A_B.C:D-0", "a", strings.Repeat("a", 128)}
	for _, v := range valid {
		if !ValidateToken(v) {
			t.Fatalf("expected %q to be valid", v)
		}
	}
	invalid := []string{"", ".", "..", "with space", "slash/key", "semi;key", strings.Repeat("a", 129), "zażółć"}
	for _, v := range invalid {
		if ValidateToken(v) {
			t.Fatalf("expected %q to be invalid", v)
		}
	}
}

func TestCreateRequestValidation(t *testing.T) {
	validFull := CreateInterWarehouseReceiptRequest{
		SourceWarehouseSymbol:      "PROD",
		DestinationWarehouseSymbol: "MAG",
		Items: []InterWarehouseReceiptItemRequest{
			{
				Symbol:      strPtr("SKU-001"),
				Quantity:    decPtr("10"),
				UnitSymbol:  strPtr("szt."),
				Description: strPtr("Opis"),
				Batches: &[]InterWarehouseReceiptBatchRequest{
					{DeliveryCode: "LOT-1", Quantity: decPtr("4"), ExpirationDate: strPtr("2027-06-30")},
					{DeliveryCode: "LOT-2", Quantity: decPtr("6")},
				},
			},
			{
				AsortymentID: int64Ptr(12345),
				Quantity:     decPtr("2.5"),
			},
		},
		DocumentDate:      strPtr("2026-12-31"),
		ExternalReference: strPtr("MRP-ADJ-1001"),
		Notes:             strPtr("Notatka"),
		CategoryName:      strPtr("Produkcja"),
		Status:            strPtr("received"),
		Subtitle:          strPtr("Korekta MRP"),
	}
	if errs := validFull.Validate(); len(errs) != 0 {
		t.Fatalf("expected valid request, got %+v", errs)
	}

	emptyBatches := []InterWarehouseReceiptBatchRequest{}
	cases := []struct {
		name string
		req  CreateInterWarehouseReceiptRequest
	}{
		{
			name: "missing warehouses",
			req: CreateInterWarehouseReceiptRequest{
				Items: []InterWarehouseReceiptItemRequest{{Symbol: strPtr("SKU-1"), Quantity: decPtr("1")}},
			},
		},
		{
			name: "empty items",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items:                      []InterWarehouseReceiptItemRequest{},
			},
		},
		{
			name: "both symbol and asortyment_id",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items: []InterWarehouseReceiptItemRequest{
					{Symbol: strPtr("SKU-1"), AsortymentID: int64Ptr(10), Quantity: decPtr("1")},
				},
			},
		},
		{
			name: "neither symbol nor asortyment_id",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items:                      []InterWarehouseReceiptItemRequest{{Quantity: decPtr("1")}},
			},
		},
		{
			name: "non-positive asortyment_id",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items:                      []InterWarehouseReceiptItemRequest{{AsortymentID: int64Ptr(0), Quantity: decPtr("1")}},
			},
		},
		{
			name: "non-positive quantity",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items:                      []InterWarehouseReceiptItemRequest{{Symbol: strPtr("SKU-1"), Quantity: decPtr("0")}},
			},
		},
		{
			name: "empty batches slice",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items:                      []InterWarehouseReceiptItemRequest{{Symbol: strPtr("SKU-1"), Quantity: decPtr("1"), Batches: &emptyBatches}},
			},
		},
		{
			name: "batch sum mismatch",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items: []InterWarehouseReceiptItemRequest{{
					Symbol:   strPtr("SKU-1"),
					Quantity: decPtr("10"),
					Batches: &[]InterWarehouseReceiptBatchRequest{
						{DeliveryCode: "LOT-1", Quantity: decPtr("3")},
						{DeliveryCode: "LOT-2", Quantity: decPtr("6")},
					},
				}},
			},
		},
		{
			name: "duplicate batch delivery_code and expiration_date",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items: []InterWarehouseReceiptItemRequest{{
					Symbol:   strPtr("SKU-1"),
					Quantity: decPtr("10"),
					Batches: &[]InterWarehouseReceiptBatchRequest{
						{DeliveryCode: "LOT-1", Quantity: decPtr("4"), ExpirationDate: strPtr("2027-06-30")},
						{DeliveryCode: "LOT-1", Quantity: decPtr("6"), ExpirationDate: strPtr("2027-06-30")},
					},
				}},
			},
		},
		{
			name: "invalid document_date",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items:                      []InterWarehouseReceiptItemRequest{{Symbol: strPtr("SKU-1"), Quantity: decPtr("1")}},
				DocumentDate:               strPtr("31-12-2026"),
			},
		},
		{
			name: "invalid status",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items:                      []InterWarehouseReceiptItemRequest{{Symbol: strPtr("SKU-1"), Quantity: decPtr("1")}},
				Status:                     strPtr("unknown_status"),
			},
		},
		{
			name: "external_reference too long",
			req: CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items:                      []InterWarehouseReceiptItemRequest{{Symbol: strPtr("SKU-1"), Quantity: decPtr("1")}},
				ExternalReference:          strPtr(strings.Repeat("x", 101)),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if errs := tc.req.Validate(); len(errs) == 0 {
				t.Fatalf("expected validation error for %q", tc.name)
			}
		})
	}
}

func TestClientCreateInterWarehouseReceipt(t *testing.T) {
	var gotMethod, gotPath, gotAPIKey, gotIdem, gotCorr, gotContentType string
	var gotBody []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAPIKey = r.Header.Get("X-Api-Key")
		gotIdem = r.Header.Get("Idempotency-Key")
		gotCorr = r.Header.Get("X-Correlation-Id")
		gotContentType = r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Correlation-Id", "corr-from-upstream")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{
			"nexoId": 501,
			"documentNumber": "MP 1/MAG/2026",
			"linkedMmNexoId": 500,
			"linkedMmDocumentNumber": "MM 1/PROD/2026",
			"sourceWarehouseSymbol": "PROD",
			"destinationWarehouseSymbol": "MAG",
			"status": "received",
			"netTotal": 120.00,
			"grossTotal": 147.60,
			"currency": "PLN",
			"documentDate": "2026-12-31"
		}`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "secret-hex-key", 5*time.Second)
	res, meta, err := client.CreateInterWarehouseReceipt(context.Background(), CreateInterWarehouseReceiptRequest{
		SourceWarehouseSymbol:      "PROD",
		DestinationWarehouseSymbol: "MAG",
		Items: []InterWarehouseReceiptItemRequest{
			{
				Symbol:   strPtr("SKU-001"),
				Quantity: decPtr("10.5"),
				Batches: &[]InterWarehouseReceiptBatchRequest{
					{DeliveryCode: "LOT-1", Quantity: decPtr("4.25"), ExpirationDate: strPtr("2027-06-30")},
					{DeliveryCode: "LOT-2", Quantity: decPtr("6.25")},
				},
			},
		},
		DocumentDate: strPtr("2026-12-31"),
		Status:       strPtr("received"),
	}, RequestMeta{
		IdempotencyKey: "mrp-mp-12345",
		CorrelationID:  "corr-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost || gotPath != "/api/v1/inter-warehouse-receipts" ||
		gotAPIKey != "secret-hex-key" || gotIdem != "mrp-mp-12345" || gotCorr != "corr-1" ||
		gotContentType != "application/json" {
		t.Fatalf("unexpected upstream request: %s %s key=%q idem=%q corr=%q ct=%q", gotMethod, gotPath, gotAPIKey, gotIdem, gotCorr, gotContentType)
	}

	// Verify upstream JSON uses camelCase and unquoted numeric quantities.
	if !strings.Contains(string(gotBody), `"sourceWarehouseSymbol":"PROD"`) ||
		!strings.Contains(string(gotBody), `"quantity":10.5`) ||
		!strings.Contains(string(gotBody), `"deliveryCode":"LOT-1"`) ||
		!strings.Contains(string(gotBody), `"quantity":4.25`) ||
		strings.Contains(string(gotBody), `"quantity":"`) {
		t.Fatalf("unexpected upstream JSON body: %s", string(gotBody))
	}

	if meta.StatusCode != http.StatusCreated || meta.CorrelationID != "corr-from-upstream" {
		t.Fatalf("unexpected meta: %+v", meta)
	}
	if res.NexoID != 501 || res.DocumentNumber != "MP 1/MAG/2026" ||
		res.LinkedMMNexoID == nil || *res.LinkedMMNexoID != 500 ||
		res.LinkedMMDocumentNumber == nil || *res.LinkedMMDocumentNumber != "MM 1/PROD/2026" ||
		!res.NetTotal.Valid || !res.NetTotal.Decimal.Equal(decimal.RequireFromString("120")) ||
		!res.GrossTotal.Valid || !res.GrossTotal.Decimal.Equal(decimal.RequireFromString("147.6")) {
		t.Fatalf("unexpected parsed response: %+v", res)
	}

	// Verify snake_case + Decimal-as-string serialization for apiMRP response.
	encoded, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(encoded, &out); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if out["nexo_id"] != float64(501) || out["net_total"] != "120" || out["gross_total"] != "147.6" || out["linked_mm_nexo_id"] != float64(500) {
		t.Fatalf("unexpected apiMRP JSON: %s", string(encoded))
	}
}

func TestClientGetOperation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/inter-warehouse-receipts/operations/mrp-mp-12345" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("X-Api-Key") != "secret-hex-key" {
			t.Fatalf("missing X-Api-Key")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status": "not_created",
			"nexoId": null,
			"documentNumber": null,
			"linkedMmNexoId": null,
			"linkedMmDocumentNumber": null,
			"error": "insufficient_stock",
			"errors": [{"errorCode": "insufficient_stock", "availableQuantity": 2.5}]
		}`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "secret-hex-key", 5*time.Second)
	op, meta, err := client.GetInterWarehouseReceiptOperation(context.Background(), "mrp-mp-12345", RequestMeta{CorrelationID: "corr-op"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meta.StatusCode != http.StatusOK || meta.CorrelationID != "corr-op" {
		t.Fatalf("unexpected meta: %+v", meta)
	}
	if op.Status != "not_created" || op.Error != "insufficient_stock" || len(op.Errors) != 1 {
		t.Fatalf("unexpected op: %+v", op)
	}
	item, ok := op.Errors[0].(map[string]any)
	if !ok || item["error_code"] != "insufficient_stock" || item["available_quantity"] != json.Number("2.5") {
		t.Fatalf("expected snake_case error item, got %#v", op.Errors[0])
	}
}

func TestClientUpstreamErrors(t *testing.T) {
	cases := []struct {
		name           string
		upstreamStatus int
		upstreamBody   string
		retryAfter     string
		wantStatus     int
		wantErrorCode  string
		wantRetryable  *bool
	}{
		{
			name:           "422 retryable insufficient_stock",
			upstreamStatus: http.StatusUnprocessableEntity,
			upstreamBody:   `{"error":"insufficient_stock","retryable":true,"errors":[{"code":"insufficient_stock","requestedQuantity":10}]}`,
			wantStatus:     http.StatusUnprocessableEntity,
			wantErrorCode:  "insufficient_stock",
			wantRetryable:  func() *bool { b := true; return &b }(),
		},
		{
			name:           "409 conflict pending",
			upstreamStatus: http.StatusConflict,
			upstreamBody:   `{"code":"pending","message":"Operation in progress"}`,
			wantStatus:     http.StatusConflict,
			wantErrorCode:  "pending",
		},
		{
			name:           "429 rate limited with Retry-After",
			upstreamStatus: http.StatusTooManyRequests,
			upstreamBody:   ``,
			retryAfter:     "30",
			wantStatus:     http.StatusTooManyRequests,
			wantErrorCode:  "rate_limited",
		},
		{
			name:           "401 mapped to 502 bridge auth error",
			upstreamStatus: http.StatusUnauthorized,
			upstreamBody:   `{"error":"invalid_api_key"}`,
			wantStatus:     http.StatusBadGateway,
			wantErrorCode:  "nexo_writer_auth_error",
		},
		{
			name:           "403 mapped to 502 bridge auth error",
			upstreamStatus: http.StatusForbidden,
			upstreamBody:   `{"error":"ip_not_allowed"}`,
			wantStatus:     http.StatusBadGateway,
			wantErrorCode:  "nexo_writer_auth_error",
		},
		{
			name:           "503 unavailable",
			upstreamStatus: http.StatusServiceUnavailable,
			upstreamBody:   `{"error":"sfera_unavailable","detail":"writer busy"}`,
			wantStatus:     http.StatusServiceUnavailable,
			wantErrorCode:  "sfera_unavailable",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.retryAfter != "" {
					w.Header().Set("Retry-After", tc.retryAfter)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.upstreamStatus)
				_, _ = w.Write([]byte(tc.upstreamBody))
			}))
			defer srv.Close()

			client := NewClient(srv.URL, "secret", 5*time.Second)
			_, _, err := client.CreateInterWarehouseReceipt(context.Background(), CreateInterWarehouseReceiptRequest{
				SourceWarehouseSymbol:      "PROD",
				DestinationWarehouseSymbol: "MAG",
				Items:                      []InterWarehouseReceiptItemRequest{{Symbol: strPtr("SKU-1"), Quantity: decPtr("1")}},
			}, RequestMeta{IdempotencyKey: "key-1"})

			var upErr *UpstreamError
			if !errors.As(err, &upErr) {
				t.Fatalf("expected UpstreamError, got %T %v", err, err)
			}
			if upErr.StatusCode != tc.wantStatus || upErr.Code != tc.wantErrorCode || upErr.Body["error"] != tc.wantErrorCode {
				t.Fatalf("unexpected error: %+v", upErr)
			}
			if upErr.RetryAfter != tc.retryAfter {
				t.Fatalf("expected Retry-After %q, got %q", tc.retryAfter, upErr.RetryAfter)
			}
			if tc.wantRetryable != nil && upErr.Body["retryable"] != *tc.wantRetryable {
				t.Fatalf("expected retryable=%v, got %#v", *tc.wantRetryable, upErr.Body["retryable"])
			}
		})
	}
}

func TestToSnakeCase(t *testing.T) {
	cases := map[string]string{
		"nexoId":                     "nexo_id",
		"linkedMmNexoId":             "linked_mm_nexo_id",
		"sourceWarehouseSymbol":      "source_warehouse_symbol",
		"HTTPStatus":                 "http_status",
		"items[0].unitSymbol":        "items[0].unit_symbol",
		"Items[0].UnitSymbol":        "items[0].unit_symbol",
		"already_snake_case":         "already_snake_case",
		"traceId":                    "trace_id",
	}
	for in, want := range cases {
		if got := toSnakeCase(in); got != want {
			t.Fatalf("toSnakeCase(%q) = %q, want %q", in, got, want)
		}
	}
}
