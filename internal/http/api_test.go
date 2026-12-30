package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"mrp-erp-api/internal/mrp"
)

type mockRepo struct {
	bom          func(context.Context) ([]mrp.BOM, error)
	wmsMovements func(context.Context, mrp.WMSMovementsFilter) ([]mrp.WMSMovement, error)
}

func (m mockRepo) BOM(ctx context.Context) ([]mrp.BOM, error) {
	if m.bom != nil {
		return m.bom(ctx)
	}
	return nil, nil
}

func (mockRepo) ProductionOrders(context.Context) ([]mrp.ProductionOrder, error) {
	return nil, nil
}

func (mockRepo) ProductionOrderStatuses(context.Context) ([]mrp.ProductionOrderStatus, error) {
	return nil, nil
}

func (mockRepo) ProductionOrderTraceability(context.Context) ([]mrp.ProductionOrderTraceability, error) {
	batchID := int64(13183)
	lot := "8626168"
	outCode := "COLSKP"
	outLot := "COLSKP/29122026445"
	fgCode := "COLSK"
	fgBatch := "COLSK/29122026543"
	erpDoc := "RW 970/12/2026"
	return []mrp.ProductionOrderTraceability{{
		OrderID:            724,
		OrderPublicID:      "730ef253-8ce8-42df-b477-1af690bfb68a",
		OrderNo:            "417/26/ZP",
		OrderStatus:        "finished",
		FinalProductCode:   &fgCode,
		FinalBatchNo:       &fgBatch,
		OrderOperationID:   1794,
		OperationSequence:  "0010",
		OperationCode:      "M",
		OperationName:      "Przygotowanie mieszaniny/roztworu",
		OperationStatus:    "finished",
		TransactionID:      17839,
		TransactionDateUTC: time.Date(2026, 12, 29, 17, 22, 52, 0, time.UTC),
		Direction:          "input",
		MovementType:       "material",
		ItemCode:           "VER",
		ItemName:           "Verisol",
		Unit:               "kg",
		BatchID:            &batchID,
		LotNumber:          &lot,
		Qty:                decimal.New(3807, -2),
		IsSettled:          true,
		ERPDocNo:           &erpDoc,
		OutputItemCode:     &outCode,
		OutputLotNumber:    &outLot,
	}}, nil
}

func (mockRepo) Suppliers(context.Context) ([]mrp.Supplier, error) {
	return nil, nil
}

func (mockRepo) Stock(context.Context) ([]mrp.Stock, error) {
	return []mrp.Stock{{ItemCode: "A", Qty: decimal.New(12345, -3)}}, nil
}

func (mockRepo) WMSLots(context.Context) ([]mrp.WMSLot, error) {
	lot := "LOT-01"
	locs := "A00-01-0-01"
	return []mrp.WMSLot{{
		BatchID:       10,
		ItemCode:      "MAT-01",
		ItemName:      "Surowiec A",
		WarehouseCode: "MGS",
		WarehouseName: "Magazyn Surowców",
		LotNumber:     &lot,
		QCStatus:      "released",
		Qty:           decimal.New(255, -1),
		ReservedQty:   decimal.New(5, -1),
		AvailableQty:  decimal.New(25, 0),
		LocationCount: 1,
		Locations:     &locs,
	}}, nil
}

func (m mockRepo) WMSMovements(ctx context.Context, filter mrp.WMSMovementsFilter) ([]mrp.WMSMovement, error) {
	if m.wmsMovements != nil {
		return m.wmsMovements(ctx, filter)
	}
	lot := "2AX2604029"
	fromWh := "MGP"
	toWh := "MGS"
	erp := "MP 5799/12/2026; MW 5799/12/2026"
	return []mrp.WMSMovement{{
		MovementID:        138539,
		MovementDateUTC:   time.Date(2026, 12, 30, 12, 24, 44, 0, time.UTC),
		Direction:         "transfer",
		MovementType:      "transfer",
		WMSModule:         "quick_transfers",
		DocumentID:        87830,
		WMSDocNo:          "5162/QZZL/WMS/12/2026",
		ERPDocNo:          &erp,
		ItemCode:          "KCAH",
		ItemName:          "Surowiec X",
		Unit:              "kg",
		BatchID:           11200,
		LotNumber:         &lot,
		Qty:               decimal.New(1336, -2),
		FromWarehouseCode: &fromWh,
		ToWarehouseCode:   &toWh,
		IsCrossWarehouse:  true,
	}}, nil
}

func (mockRepo) Items(context.Context) ([]mrp.Item, error) {
	return []mrp.Item{{ItemCode: "NEXO-1"}}, nil
}

func (mockRepo) ItemUnits(context.Context) ([]mrp.ItemUnit, error) {
	base := "kg"
	return []mrp.ItemUnit{{
		ItemCode:         "NEXO-1",
		ItemName:         "Surowiec A",
		Unit:             "szt",
		BaseUnit:         &base,
		UnitQty:          decimal.NullDecimal{Decimal: decimal.New(1, 0), Valid: true},
		BaseQty:          decimal.NullDecimal{Decimal: decimal.New(25, 0), Valid: true},
		ToBaseFactor:     decimal.NullDecimal{Decimal: decimal.New(25, 0), Valid: true},
		ConversionSource: "item",
	}}, nil
}

func (mockRepo) Lots(context.Context) ([]mrp.Lot, error) {
	return []mrp.Lot{{LotID: 1, ItemCode: "NEXO-1", WarehouseCode: "MGS", QCStatus: "released", Qty: decimal.New(10, 0)}}, nil
}

func (mockRepo) PurchaseOrders(context.Context) ([]mrp.PurchaseOrder, error) {
	return nil, nil
}

func (mockRepo) PurchaseOrderRealizations(context.Context) ([]mrp.PurchaseOrderRealization, error) {
	return []mrp.PurchaseOrderRealization{{OrderNo: "ZD/1", PZNo: "PZ/1", OrderLineNo: 1, PZLineNo: 1, ItemCode: "A", OrderQty: decimal.New(10, 0), RealizedQty: decimal.New(10, 0), PZQty: decimal.New(10, 0), EffectivePZQty: decimal.New(10, 0)}}, nil
}

func (mockRepo) PurchaseOrderCorrections(context.Context) ([]mrp.PurchaseOrderCorrection, error) {
	return []mrp.PurchaseOrderCorrection{{CorrectionType: "KPZ", CorrectionNo: "KPZ/1", LineNo: 1, QtyAfter: decimal.New(10, 0)}}, nil
}

func get(h http.Handler, path, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestHealthAndAuth(t *testing.T) {
	h := New(mockRepo{}, "valid", time.Second)
	if w := get(h, "/health", ""); w.Code != 200 || w.Body.String() != `{"status":"ok"}` {
		t.Fatalf("health: %d %s", w.Code, w.Body)
	}
	for path, source := range map[string]string{
		"/api/v1/bom":                             "wms",
		"/api/v1/production-orders":               "wms",
		"/api/v1/production-orders/statuses":      "wms",
		"/api/v1/production-orders/traceability":  "wms",
		"/api/v1/nexo/suppliers":                  "nexo",
		"/api/v1/wms/stock":                       "wms",
		"/api/v1/wms/lots":                        "wms",
		"/api/v1/wms/movements":                   "wms",
		"/api/v1/nexo/items":                      "nexo",
		"/api/v1/nexo/items/units":                  "nexo",
		"/api/v1/nexo/lots":                         "nexo",
		"/api/v1/nexo/purchase-orders":              "nexo",
		"/api/v1/nexo/purchase-orders/realizations": "nexo",
		"/api/v1/nexo/purchase-orders/corrections":  "nexo",
	} {
		t.Run(path, func(t *testing.T) {
			for _, auth := range []string{"", "Bearer wrong", "Basic valid"} {
				if w := get(h, path, auth); w.Code != 401 || w.Body.String() != `{"error":"unauthorized"}` {
					t.Fatalf("auth: %d %s", w.Code, w.Body)
				}
			}
			w := get(h, path, "Bearer valid")
			var result struct {
				Source  string           `json:"source"`
				Fetched time.Time        `json:"fetched_at"`
				Count   *int             `json:"count"`
				Data    []map[string]any `json:"data"`
			}
			if w.Code != 200 || w.Header().Get("Content-Type") != "application/json" ||
				json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Source != source ||
				result.Fetched.IsZero() || result.Fetched.Location() != time.UTC ||
				result.Data == nil || result.Count == nil || *result.Count != len(result.Data) {
				t.Fatalf("invalid response: %d %s", w.Code, w.Body)
			}
			if path == "/api/v1/nexo/items" && (*result.Count != 1 || result.Data[0]["item_code"] != "NEXO-1") {
				t.Fatalf("invalid items: %s", w.Body)
			}
			if path == "/api/v1/nexo/items/units" && (*result.Count != 1 || result.Data[0]["to_base_factor"] != "25" || result.Data[0]["conversion_source"] != "item") {
				t.Fatalf("invalid item units: %s", w.Body)
			}
			if path == "/api/v1/nexo/lots" && (*result.Count != 1 || result.Data[0]["qc_status"] != "released") {
				t.Fatalf("invalid lots: %s", w.Body)
			}
			if path == "/api/v1/nexo/purchase-orders/realizations" && (*result.Count != 1 || result.Data[0]["pz_no"] != "PZ/1") {
				t.Fatalf("invalid purchase order realizations: %s", w.Body)
			}
			if path == "/api/v1/nexo/purchase-orders/corrections" && (*result.Count != 1 || result.Data[0]["correction_no"] != "KPZ/1") {
				t.Fatalf("invalid purchase order corrections: %s", w.Body)
			}
			if path == "/api/v1/wms/stock" && (*result.Count != 1 || result.Data[0]["qty"] != "12.345") {
				t.Fatalf("invalid stock: %s", w.Body)
			}
			if path == "/api/v1/wms/lots" && (*result.Count != 1 || result.Data[0]["item_code"] != "MAT-01" || result.Data[0]["lot_number"] != "LOT-01" || result.Data[0]["qty"] != "25.5" || result.Data[0]["qc_status"] != "released") {
				t.Fatalf("invalid wms lots: %s", w.Body)
			}
			if path == "/api/v1/wms/movements" && (*result.Count != 1 || result.Data[0]["direction"] != "transfer" || result.Data[0]["movement_type"] != "transfer" || result.Data[0]["lot_number"] != "2AX2604029" || result.Data[0]["qty"] != "13.36" || result.Data[0]["is_cross_warehouse"] != true) {
				t.Fatalf("invalid wms movements: %s", w.Body)
			}
			if path == "/api/v1/production-orders/traceability" && (*result.Count != 1 || result.Data[0]["order_no"] != "417/26/ZP" || result.Data[0]["direction"] != "input" || result.Data[0]["movement_type"] != "material" || result.Data[0]["lot_number"] != "8626168" || result.Data[0]["qty"] != "38.07" || result.Data[0]["output_lot_number"] != "COLSKP/29122026445" || result.Data[0]["erp_doc_no"] != "RW 970/12/2026") {
				t.Fatalf("invalid production order traceability: %s", w.Body)
			}
		})
	}
}

func TestBOMDefaultFilter(t *testing.T) {
	h := New(mockRepo{bom: func(context.Context) ([]mrp.BOM, error) {
		return []mrp.BOM{{RecipeID: 1}, {RecipeID: 2, IsDefault: true}, {RecipeID: 2, IsDefault: true}}, nil
	}}, "valid", time.Second)
	for query, count := range map[string]int{"": 3, "?default=false": 3, "?default=true": 2} {
		w := get(h, "/api/v1/bom"+query, "Bearer valid")
		var result envelope[mrp.BOM]
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Count != count || len(result.Data) != count {
			t.Fatalf("%s: %d %s", query, w.Code, w.Body)
		}
		for _, row := range result.Data {
			if query == "?default=true" && !row.IsDefault {
				t.Fatalf("unexpected recipe %d", row.RecipeID)
			}
		}
	}
	for _, value := range []string{"invalid", "", "true&default=false"} {
		w := get(h, "/api/v1/bom?default="+value, "Bearer valid")
		if w.Code != 400 || w.Body.String() != `{"error":"invalid_parameter"}` {
			t.Fatalf("%s: %d %s", value, w.Code, w.Body)
		}
	}
}

func TestWMSMovementsQueryParams(t *testing.T) {
	var gotFilter mrp.WMSMovementsFilter
	h := New(mockRepo{wmsMovements: func(_ context.Context, f mrp.WMSMovementsFilter) ([]mrp.WMSMovement, error) {
		gotFilter = f
		return []mrp.WMSMovement{}, nil
	}}, "valid", time.Second)

	// Default (no params)
	if w := get(h, "/api/v1/wms/movements", "Bearer valid"); w.Code != 200 {
		t.Fatalf("default: %d %s", w.Code, w.Body)
	}
	if gotFilter.From != nil || gotFilter.ToExclusive != nil || gotFilter.IncludeStaging {
		t.Fatalf("unexpected default filter: %+v", gotFilter)
	}

	// Valid from, to, include_staging=true
	if w := get(h, "/api/v1/wms/movements?from=2026-12-01&to=2026-12-31&include_staging=true", "Bearer valid"); w.Code != 200 {
		t.Fatalf("filtered: %d %s", w.Code, w.Body)
	}
	wantFrom := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	wantToExcl := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	if gotFilter.From == nil || !gotFilter.From.Equal(wantFrom) ||
		gotFilter.ToExclusive == nil || !gotFilter.ToExclusive.Equal(wantToExcl) ||
		!gotFilter.IncludeStaging {
		t.Fatalf("unexpected parsed filter: %+v", gotFilter)
	}

	// Single-day range (from == to) and include_staging=false
	if w := get(h, "/api/v1/wms/movements?from=2026-12-15&to=2026-12-15&include_staging=false", "Bearer valid"); w.Code != 200 {
		t.Fatalf("single day: %d %s", w.Code, w.Body)
	}
	if gotFilter.IncludeStaging || gotFilter.From == nil || gotFilter.ToExclusive == nil ||
		!gotFilter.ToExclusive.Equal(time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected single-day filter: %+v", gotFilter)
	}

	// Invalid parameters
	for _, query := range []string{
		"?from=invalid",
		"?from=",
		"?from=2026-12-01&from=2026-12-02",
		"?to=2026/12/31",
		"?to=",
		"?to=2026-12-01&to=2026-12-02",
		"?from=2026-12-10&to=2026-12-09",
		"?include_staging=yes",
		"?include_staging=",
		"?include_staging=true&include_staging=false",
	} {
		w := get(h, "/api/v1/wms/movements"+query, "Bearer valid")
		if w.Code != 400 || w.Body.String() != `{"error":"invalid_parameter"}` {
			t.Fatalf("%s: expected 400 invalid_parameter, got %d %s", query, w.Code, w.Body)
		}
	}
}

func TestDatabaseErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		load   func(context.Context) ([]mrp.BOM, error)
		status int
		body   string
	}{
		{"database", func(context.Context) ([]mrp.BOM, error) {
			return nil, errors.New("private connection details")
		}, 502, `{"error":"database_error"}`},
		{"timeout", func(ctx context.Context) ([]mrp.BOM, error) {
			if _, ok := ctx.Deadline(); !ok {
				return nil, errors.New("missing deadline")
			}
			<-ctx.Done()
			return nil, ctx.Err()
		}, 504, `{"error":"query_timeout"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := New(mockRepo{bom: tc.load}, "valid", 20*time.Millisecond)
			w := get(h, "/api/v1/bom", "Bearer valid")
			if w.Code != tc.status || w.Body.String() != tc.body {
				t.Fatalf("got %d %s", w.Code, w.Body)
			}
		})
	}
}
