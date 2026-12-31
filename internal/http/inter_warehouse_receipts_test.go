package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mrp-erp-api/internal/nexowriter"
)

func doRequest(h http.Handler, method, path, auth string, body string, headers map[string]string) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body != "" {
		reader = bytes.NewReader([]byte(body))
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestInterWarehouseReceiptsWhenNotConfigured(t *testing.T) {
	h := New(mockRepo{}, "valid", time.Second)

	// Auth still enforced before checking writer availability.
	if w := doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "", `{}`, nil); w.Code != 401 {
		t.Fatalf("expected 401 without auth on POST, got %d %s", w.Code, w.Body)
	}
	if w := doRequest(h, http.MethodGet, "/api/v1/nexo/inter-warehouse-receipts/operations/mrp-1", "", "", nil); w.Code != 401 {
		t.Fatalf("expected 401 without auth on GET operation, got %d %s", w.Code, w.Body)
	}

	// Returns 503 when NexoWriter is not configured.
	if w := doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", `{}`, map[string]string{"Idempotency-Key": "mrp-1"}); w.Code != 503 || w.Body.String() != `{"error":"nexo_writer_not_configured"}` {
		t.Fatalf("expected 503 not configured on POST, got %d %s", w.Code, w.Body)
	}
	if w := doRequest(h, http.MethodGet, "/api/v1/nexo/inter-warehouse-receipts/operations/mrp-1", "Bearer valid", "", nil); w.Code != 503 || w.Body.String() != `{"error":"nexo_writer_not_configured"}` {
		t.Fatalf("expected 503 not configured on GET operation, got %d %s", w.Code, w.Body)
	}

	// Existing read-only routes remain unaffected.
	if w := get(h, "/api/v1/nexo/items", "Bearer valid"); w.Code != 200 {
		t.Fatalf("expected existing GET route to still return 200, got %d %s", w.Code, w.Body)
	}
}

func TestInterWarehouseReceiptsMethodNotAllowed(t *testing.T) {
	h := New(mockRepo{}, "valid", time.Second)

	w := doRequest(h, http.MethodGet, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", "", nil)
	if w.Code != 405 || w.Header().Get("Allow") != "POST" || w.Body.String() != `{"error":"method_not_allowed"}` {
		t.Fatalf("GET on create route: %d allow=%q %s", w.Code, w.Header().Get("Allow"), w.Body)
	}

	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts/operations/mrp-1", "Bearer valid", "", nil)
	if w.Code != 405 || w.Header().Get("Allow") != "GET, HEAD" || w.Body.String() != `{"error":"method_not_allowed"}` {
		t.Fatalf("POST on operation route: %d allow=%q %s", w.Code, w.Header().Get("Allow"), w.Body)
	}
}

func TestInterWarehouseReceiptsValidation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("upstream should not be called on local validation failure")
	}))
	defer srv.Close()

	client := nexowriter.NewClient(srv.URL, "secret", time.Second)
	h := New(mockRepo{}, "valid", time.Second, WithNexoWriter(client))

	validBody := `{"source_warehouse_symbol":"PROD","destination_warehouse_symbol":"MAG","items":[{"symbol":"SKU-1","quantity":"10"}]}`

	// Missing Idempotency-Key
	w := doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", validBody, nil)
	if w.Code != 400 || w.Body.String() != `{"error":"invalid_idempotency_key"}` {
		t.Fatalf("missing idem key: %d %s", w.Code, w.Body)
	}

	// Invalid Idempotency-Key
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", validBody, map[string]string{"Idempotency-Key": "bad key!"})
	if w.Code != 400 || w.Body.String() != `{"error":"invalid_idempotency_key"}` {
		t.Fatalf("invalid idem key: %d %s", w.Code, w.Body)
	}

	// Invalid X-Correlation-Id
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", validBody, map[string]string{
		"Idempotency-Key":  "mrp-mp-1",
		"X-Correlation-Id": "bad corr",
	})
	if w.Code != 400 || w.Body.String() != `{"error":"invalid_correlation_id"}` {
		t.Fatalf("invalid correlation id: %d %s", w.Code, w.Body)
	}

	// Unknown JSON field rejected
	unknownBody := `{"source_warehouse_symbol":"PROD","destination_warehouse_symbol":"MAG","items":[{"symbol":"SKU-1","quantity":"10"}],"unexpectedField":true}`
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", unknownBody, map[string]string{"Idempotency-Key": "mrp-mp-1"})
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"error":"invalid_request"`) {
		t.Fatalf("unknown field: %d %s", w.Code, w.Body)
	}

	// Trailing JSON garbage rejected
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", validBody+`{}`, map[string]string{"Idempotency-Key": "mrp-mp-1"})
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"error":"invalid_request"`) {
		t.Fatalf("trailing json: %d %s", w.Code, w.Body)
	}

	// Semantic payload validation error
	badPayload := `{"source_warehouse_symbol":"PROD","destination_warehouse_symbol":"MAG","items":[{"symbol":"SKU-1","quantity":"10","batches":[{"delivery_code":"LOT-1","quantity":"4"}]}]}`
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", badPayload, map[string]string{"Idempotency-Key": "mrp-mp-1"})
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"error":"validation_error"`) || !strings.Contains(w.Body.String(), `"sum of batch quantities must equal item quantity"`) {
		t.Fatalf("batch sum mismatch: %d %s", w.Code, w.Body)
	}

	// Invalid idempotencyKey path parameter on GET
	w = doRequest(h, http.MethodGet, "/api/v1/nexo/inter-warehouse-receipts/operations/bad%20key", "Bearer valid", "", nil)
	if w.Code != 400 || w.Body.String() != `{"error":"invalid_idempotency_key"}` {
		t.Fatalf("invalid op key: %d %s", w.Code, w.Body)
	}
}

func TestInterWarehouseReceiptsEndToEnd(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "sfera-hex-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if corr := r.Header.Get("X-Correlation-Id"); corr != "" {
			w.Header().Set("X-Correlation-Id", corr)
		}

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/inter-warehouse-receipts":
			switch r.Header.Get("Idempotency-Key") {
			case "mrp-ok":
				var payload map[string]any
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatalf("decode upstream payload: %v", err)
				}
				if payload["sourceWarehouseSymbol"] != "PROD" || payload["destinationWarehouseSymbol"] != "MAG" ||
					payload["externalReference"] != "MRP-ADJ-1001" || payload["categoryName"] != "Produkcja" ||
					payload["subtitle"] != "Korekta MRP" {
					t.Fatalf("unexpected upstream payload: %#v", payload)
				}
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
			case "mrp-422-retry":
				w.WriteHeader(http.StatusUnprocessableEntity)
				_, _ = w.Write([]byte(`{"error":"insufficient_stock","retryable":true,"errors":[{"code":"insufficient_stock","symbol":"SKU-001","availableQuantity":3}]}`))
			case "mrp-409":
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"error":"pending","message":"Operation still running"}`))
			case "mrp-429":
				w.Header().Set("Retry-After", "45")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"rate_limit_exceeded"}`))
			case "mrp-503":
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"error":"sfera_unavailable"}`))
			case "mrp-slow":
				time.Sleep(150 * time.Millisecond)
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{}`))
			default:
				w.WriteHeader(http.StatusInternalServerError)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/inter-warehouse-receipts/operations/mrp-ok":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{
				"status": "created",
				"nexoId": 501,
				"documentNumber": "MP 1/MAG/2026",
				"linkedMmNexoId": 500,
				"linkedMmDocumentNumber": "MM 1/PROD/2026",
				"error": null,
				"errors": []
			}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/inter-warehouse-receipts/operations/mrp-missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"operation_not_found"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer upstream.Close()

	client := nexowriter.NewClient(upstream.URL, "sfera-hex-key", 60*time.Millisecond)
	h := New(mockRepo{}, "valid", time.Second, WithNexoWriter(client))

	fullBody := `{
		"source_warehouse_symbol": "PROD",
		"destination_warehouse_symbol": "MAG",
		"items": [
			{
				"symbol": "SKU-001",
				"quantity": "10",
				"unit_symbol": "szt.",
				"description": "Opis pozycji",
				"batches": [
					{ "delivery_code": "LOT-2026-01", "quantity": "4", "expiration_date": "2027-06-30" },
					{ "delivery_code": "LOT-2026-02", "quantity": 6 }
				]
			},
			{
				"asortyment_id": 12345,
				"quantity": 2.5
			}
		],
		"document_date": "2026-12-31",
		"external_reference": "MRP-ADJ-1001",
		"notes": "Wyrównanie magazynowe z MRP",
		"category_name": "Produkcja",
		"status": "received",
		"subtitle": "Korekta MRP"
	}`

	// 1. 201 Created
	w := doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", fullBody, map[string]string{
		"Idempotency-Key":  "mrp-ok",
		"X-Correlation-Id": "trace-1",
	})
	if w.Code != 201 || w.Header().Get("X-Correlation-Id") != "trace-1" {
		t.Fatalf("create 201: %d corr=%q %s", w.Code, w.Header().Get("X-Correlation-Id"), w.Body)
	}
	var created map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode 201: %v", err)
	}
	if created["nexo_id"] != float64(501) || created["document_number"] != "MP 1/MAG/2026" ||
		created["linked_mm_nexo_id"] != float64(500) || created["linked_mm_document_number"] != "MM 1/PROD/2026" ||
		created["net_total"] != "120" || created["gross_total"] != "147.6" || created["currency"] != "PLN" ||
		created["document_date"] != "2026-12-31" {
		t.Fatalf("unexpected 201 body: %s", w.Body)
	}

	// 2. GET operation created
	w = doRequest(h, http.MethodGet, "/api/v1/nexo/inter-warehouse-receipts/operations/mrp-ok", "Bearer valid", "", map[string]string{
		"X-Correlation-Id": "trace-2",
	})
	if w.Code != 200 || w.Header().Get("X-Correlation-Id") != "trace-2" {
		t.Fatalf("get op 200: %d %s", w.Code, w.Body)
	}
	var op map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &op); err != nil {
		t.Fatalf("decode op: %v", err)
	}
	if op["status"] != "created" || op["nexo_id"] != float64(501) || op["error"] != nil {
		t.Fatalf("unexpected op body: %s", w.Body)
	}

	// 3. GET operation 404
	w = doRequest(h, http.MethodGet, "/api/v1/nexo/inter-warehouse-receipts/operations/mrp-missing", "Bearer valid", "", nil)
	if w.Code != 404 || !strings.Contains(w.Body.String(), `"error":"operation_not_found"`) {
		t.Fatalf("get op 404: %d %s", w.Code, w.Body)
	}

	// 4. 422 retryable preserved with normalized keys
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", fullBody, map[string]string{"Idempotency-Key": "mrp-422-retry"})
	if w.Code != 422 || !strings.Contains(w.Body.String(), `"retryable":true`) || !strings.Contains(w.Body.String(), `"available_quantity":3`) {
		t.Fatalf("422 retryable: %d %s", w.Code, w.Body)
	}

	// 5. 409 conflict
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", fullBody, map[string]string{"Idempotency-Key": "mrp-409"})
	if w.Code != 409 || !strings.Contains(w.Body.String(), `"error":"pending"`) {
		t.Fatalf("409 conflict: %d %s", w.Code, w.Body)
	}

	// 6. 429 rate limited with Retry-After
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", fullBody, map[string]string{"Idempotency-Key": "mrp-429"})
	if w.Code != 429 || w.Header().Get("Retry-After") != "45" || !strings.Contains(w.Body.String(), `"error":"rate_limit_exceeded"`) {
		t.Fatalf("429: %d retry=%q %s", w.Code, w.Header().Get("Retry-After"), w.Body)
	}

	// 7. 503 unavailable from upstream
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", fullBody, map[string]string{"Idempotency-Key": "mrp-503"})
	if w.Code != 503 || !strings.Contains(w.Body.String(), `"error":"sfera_unavailable"`) {
		t.Fatalf("503: %d %s", w.Code, w.Body)
	}

	// 8. 504 timeout
	w = doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", fullBody, map[string]string{"Idempotency-Key": "mrp-slow"})
	if w.Code != 504 || w.Body.String() != `{"error":"nexo_writer_timeout"}` {
		t.Fatalf("504 timeout: %d %s", w.Code, w.Body)
	}

	// 9. Upstream auth failure mapped to 502 (not 401!)
	badAuthClient := nexowriter.NewClient(upstream.URL, "wrong-key", time.Second)
	hBadAuth := New(mockRepo{}, "valid", time.Second, WithNexoWriter(badAuthClient))
	w = doRequest(hBadAuth, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", fullBody, map[string]string{"Idempotency-Key": "mrp-ok"})
	if w.Code != 502 || w.Body.String() != `{"error":"nexo_writer_auth_error"}` {
		t.Fatalf("upstream 401 -> 502: %d %s", w.Code, w.Body)
	}
}

func TestInterWarehouseReceiptsUpstreamUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := srv.URL
	srv.Close()

	client := nexowriter.NewClient(closedURL, "secret", time.Second)
	h := New(mockRepo{}, "valid", time.Second, WithNexoWriter(client))

	body := `{"source_warehouse_symbol":"PROD","destination_warehouse_symbol":"MAG","items":[{"symbol":"SKU-1","quantity":"1"}]}`
	w := doRequest(h, http.MethodPost, "/api/v1/nexo/inter-warehouse-receipts", "Bearer valid", body, map[string]string{"Idempotency-Key": "mrp-down"})
	if w.Code != 503 || w.Body.String() != `{"error":"nexo_writer_unavailable"}` {
		t.Fatalf("unreachable upstream: %d %s", w.Code, w.Body)
	}
}
