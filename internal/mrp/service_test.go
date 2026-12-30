package mrp

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestBOMWithMissingLinks(t *testing.T) {
	wms, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer wms.Close()
	rows := sqlmock.NewRows([]string{
		"recipe_id", "recipe_name", "revision", "is_last_revision", "is_default", "status", "approved", "archived",
		"deleted_at_utc", "item_code", "item_name", "base_qty", "base_unit", "bom_line_id",
		"operation_id", "output_bom_line_id", "component_type", "component_code", "component_name",
		"qty", "unit", "qty_type",
	}).AddRow(12, "R", 1, false, true, "Approved", true, false, nil, nil, nil, nil, nil,
		23, 45, nil, "SemiFinishedProduct", "S1", "Profil", "1.125", "kg", "Fixed")
	mock.ExpectQuery(`FROM production_recipes`).WillReturnRows(rows)
	items, err := (Service{WMS: wms}).BOM(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !items[0].Approved || items[0].IsLastRevision || items[0].BaseQty.Valid ||
		!items[0].IsDefault || items[0].Status != "Approved" ||
		items[0].ItemCode != nil || items[0].ComponentCode == nil || *items[0].ComponentCode != "S1" ||
		items[0].Qty.String() != "1.125" || items[0].OperationID != 45 {
		t.Fatalf("unexpected BOM: %+v", items)
	}
}

func TestProductionOrderDemand(t *testing.T) {
	wms, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer wms.Close()
	start := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	columns := []string{
		"source_type", "order_no", "order_public_id", "plan_no", "order_type", "plan_public_id", "position_id", "status",
		"planned_start_date", "planned_end_date", "deadline_date",
		"product_code", "product_name", "product_qty", "product_unit", "batch_no",
		"item_code", "item_name", "unit", "bom_type",
		"qty", "issued_qty", "remaining_qty",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("plan", "P1", nil, "P1", "Kontrakt", "001", 10, "new", start, end, end,
			"FG1", "Produkt 1", "500", "szt", nil,
			"M1", "Blacha", "kg", "Material", []byte("123.456789"), "0", []byte("123.456789")).
		AddRow("order", "230/26/ZP", "002", nil, "Produkcja Brand", "002", 230, "inproduction", start, end, end,
			"FG2", "Produkt 2", "100", "szt", "/28112026331",
			"M2", "Butelka", "szt", "Material", "100", "98", "2")
	mock.ExpectQuery(`FROM production_plans`).WillReturnRows(rows)
	orders, err := (Service{WMS: wms}).ProductionOrders(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(orders)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{
			"source_type": "plan", "order_no": "P1", "plan_public_id": "001",
			"order_public_id": nil, "plan_no": "P1", "order_type": "Kontrakt",
			"position_id": float64(10), "status": "new",
			"planned_start_date": "2026-12-21T00:00:00Z", "planned_end_date": "2026-12-23T00:00:00Z",
			"deadline_date": "2026-12-23T00:00:00Z",
			"product_code": "FG1", "product_name": "Produkt 1", "product_qty": "500", "product_unit": "szt", "batch_no": nil,
			"item_code": "M1", "item_name": "Blacha", "unit": "kg", "bom_type": "Material",
			"qty": "123.456789", "issued_qty": "0", "remaining_qty": "123.456789",
		},
		{
			"source_type": "order", "order_no": "230/26/ZP", "plan_public_id": "002",
			"order_public_id": "002", "plan_no": nil, "order_type": "Produkcja Brand",
			"position_id": float64(230), "status": "inproduction",
			"planned_start_date": "2026-12-21T00:00:00Z", "planned_end_date": "2026-12-23T00:00:00Z",
			"deadline_date": "2026-12-23T00:00:00Z",
			"product_code": "FG2", "product_name": "Produkt 2", "product_qty": "100", "product_unit": "szt", "batch_no": "/28112026331",
			"item_code": "M2", "item_name": "Butelka", "unit": "szt", "bom_type": "Material",
			"qty": "100", "issued_qty": "98", "remaining_qty": "2",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected demand: %s", payload)
	}
}

func TestProductionOrderStatuses(t *testing.T) {
	wms, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer wms.Close()
	updated := time.Date(2026, 12, 21, 14, 30, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{
		"order_id", "order_public_id", "order_no", "plan_no", "plan_public_id", "order_type", "status",
		"planned_start_date", "planned_end_date", "deadline_date", "actual_start_date", "actual_end_date",
		"product_code", "product_name", "product_qty", "product_unit", "batch_no", "updated_at_utc",
	}).AddRow(9, "009", "Z9", nil, nil, "Kontrakt", "finished", nil, nil, nil, nil, updated,
		"FG", "Produkt", "10.5", "kg", "B1", updated)
	mock.ExpectQuery(`FROM production_orders AS ord`).WillReturnRows(rows)
	got, err := (Service{WMS: wms}).ProductionOrderStatuses(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].OrderPublicID != "009" || got[0].PlanPublicID != nil ||
		got[0].Status != "finished" || got[0].ActualEndDate == nil || !got[0].UpdatedAtUTC.Equal(updated) ||
		!got[0].ProductQty.Valid || got[0].ProductQty.Decimal.String() != "10.5" {
		t.Fatalf("unexpected status: %+v", got)
	}
}

func TestSuppliers(t *testing.T) {
	nexo, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer nexo.Close()
	rows := sqlmock.NewRows([]string{
		"supplier_id", "short_name", "name", "nip", "nip_eu", "eu_taxpayer", "regon", "krs", "active", "notes",
		"email", "emails", "phone", "phones", "website", "street", "postal_code", "city", "country", "country_code",
		"address_full", "groups", "tags", "flag", "delivery_quality", "avg_lead_time_days", "supplied_items_count", "payment_terms_days",
	}).AddRow(1, "Firma", nil, "001", nil, false, nil, nil, true, nil,
		"a@example.org", "a@example.org; b@example.org", "123", nil, nil, nil, nil, "Gdynia", nil, "PL",
		nil, "Dostawcy", nil, nil, "A", "2.5", 3, 14)
	mock.ExpectQuery(`FROM ModelDanychContainer\.PodmiotGrupa`).WillReturnRows(rows)
	got, err := (Service{Nexo: nexo}).Suppliers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Email == nil || *got[0].Email != "a@example.org" ||
		got[0].City == nil || *got[0].City != "Gdynia" || got[0].Groups == nil || *got[0].Groups != "Dostawcy" ||
		got[0].AvgLeadTimeDays.Decimal.String() != "2.5" || got[0].SuppliedItemsCount != 3 ||
		got[0].PaymentTermsDays == nil || *got[0].PaymentTermsDays != 14 {
		t.Fatalf("unexpected supplier: %+v", got)
	}
}

func TestLots(t *testing.T) {
	nexo, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer nexo.Close()
	expiry := time.Date(2028, 9, 21, 0, 0, 0, 0, time.UTC)
	receipt := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	columns := []string{
		"lot_id", "item_code", "item_name", "material_group", "item_type", "unit", "warehouse_code", "warehouse_name",
		"lot_number", "expiry_date", "receipt_date", "qc_status",
		"qty", "reserved_qty", "available_qty",
		"receipt_doc_type", "receipt_doc_no", "receipt_qty", "receipt_currency", "receipt_fx_rate",
		"unit_cost", "unit_cost_pln", "additional_cost_pln", "stock_value_pln", "cost_corrected", "cost_doc_no",
	}
	rows := sqlmock.NewRows(columns).
		AddRow(116766, "A", "Surowiec A", "Oleje", "Towar", "kg", "MGS", "Magazyn Surowców",
			"LOT-01", expiry, receipt, "released", []byte("510.5"), "15", []byte("495.5"),
			"PZ", "PZ 153/12/2026", "600", "EUR", "4.4316",
			"19.35", "85.75146", "0", "43776.12", true, "FZ 170/12/2026").
		AddRow(116767, "B", "Surowiec B", nil, "Towar", nil, "MKJ", "Magazyn Kontroli Jakości",
			nil, nil, receipt, "pending_qc", "10", "0", "10",
			nil, nil, nil, nil, nil,
			nil, nil, "0", nil, false, nil)
	mock.ExpectQuery(`FROM ModelDanychContainer\.Przychody`).WillReturnRows(rows)
	lots, err := (Service{Nexo: nexo}).Lots(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(lots)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{
			"lot_id": float64(116766), "item_code": "A", "item_name": "Surowiec A", "unit": "kg",
			"material_group": "Oleje", "item_type": "Towar",
			"warehouse_code": "MGS", "warehouse_name": "Magazyn Surowców",
			"lot_number": "LOT-01", "expiry_date": "2028-09-21T00:00:00Z", "receipt_date": "2026-11-29T00:00:00Z",
			"qc_status": "released", "qty": "510.5", "reserved_qty": "15", "available_qty": "495.5",
			"receipt_doc_type": "PZ", "receipt_doc_no": "PZ 153/12/2026", "receipt_qty": "600",
			"receipt_currency": "EUR", "receipt_fx_rate": "4.4316",
			"unit_cost": "19.35", "unit_cost_pln": "85.75146", "additional_cost_pln": "0",
			"stock_value_pln": "43776.12", "cost_corrected": true, "cost_doc_no": "FZ 170/12/2026",
		},
		{
			"lot_id": float64(116767), "item_code": "B", "item_name": "Surowiec B", "unit": nil,
			"material_group": nil, "item_type": "Towar",
			"warehouse_code": "MKJ", "warehouse_name": "Magazyn Kontroli Jakości",
			"lot_number": nil, "expiry_date": nil, "receipt_date": "2026-11-29T00:00:00Z",
			"qc_status": "pending_qc", "qty": "10", "reserved_qty": "0", "available_qty": "10",
			"receipt_doc_type": nil, "receipt_doc_no": nil, "receipt_qty": nil,
			"receipt_currency": nil, "receipt_fx_rate": nil,
			"unit_cost": nil, "unit_cost_pln": nil, "additional_cost_pln": "0",
			"stock_value_pln": nil, "cost_corrected": false, "cost_doc_no": nil,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected lot mapping: %s", payload)
	}
}

func TestPurchaseOrders(t *testing.T) {
	nexo, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer nexo.Close()
	issued := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	due := issued.AddDate(0, 0, 5)
	delivery := issued.AddDate(0, 0, 3)
	receipt := issued.AddDate(0, 0, 2)
	columns := []string{
		"order_no", "status", "flag", "delivery_status", "supplier", "supplier_nip", "order_date", "order_due_date",
		"expected_delivery_date", "warehouse_code", "line_no", "item_code", "item_name", "unit",
		"qty", "base_qty", "received_qty", "remaining_qty", "net_price", "net_amount", "gross_amount", "currency", "notes",
		"pz_qty", "pz_count", "pz_numbers", "last_receipt_date",
		"invoiced_qty", "invoiced_net_amount", "invoiced_gross_amount", "invoiced_currency",
		"invoiced_net_amount_pln", "invoiced_gross_amount_pln",
		"fz_count", "fz_numbers", "fz_external_numbers",
		"kpz_count", "kpz_numbers", "kpz_qty_diff", "last_kpz_date",
		"kfz_count", "kfz_numbers", "kfz_external_numbers", "last_kfz_date",
		"kfz_qty_diff", "kfz_net_amount_diff", "kfz_gross_amount_diff",
		"kfz_net_amount_pln_diff", "kfz_gross_amount_pln_diff",
	}
	kpzDate := issued.AddDate(0, 0, 3)
	kfzDate := issued.AddDate(0, 0, 4)
	rows := sqlmock.NewRows(columns).
		AddRow("ZD/1", "Do realizacji", "W trakcie przyjmowania (WMS)", "partial", "Firma", "0123456789", issued, due, delivery, "M1",
			2, "A", "Blacha", "kg", []byte("10.25"), "1025", "4", "6.25", "12.345678", "126.54", "155.64", "PLN", "Pilne",
			"4", 1, "PZ/1", receipt,
			"4", "49.38", "60.74", "PLN", "49.38", "60.74", 1, "FZ/1", "FV/2026/1",
			1, "KPZ/1", "-1", kpzDate,
			1, "KFZ/1", "FK/2026/1", kfzDate, "-1", "-12.35", "-15.19", "-12.35", "-15.19").
		AddRow("ZD/2", nil, nil, "open", nil, nil, nil, nil, nil, nil,
			1, "B", "Profil", nil, "5", nil, "0", "5", nil, nil, nil, nil, nil,
			"0", 0, nil, nil,
			"0", nil, nil, nil, nil, nil, 0, nil, nil,
			0, nil, "0", nil,
			0, nil, nil, nil, "0", nil, nil, nil, nil)
	mock.ExpectQuery(`FROM ModelDanychContainer\.Dokumenty`).WillReturnRows(rows)
	orders, err := (Service{Nexo: nexo}).PurchaseOrders(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(orders)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{
			"order_no": "ZD/1", "status": "Do realizacji", "flag": "W trakcie przyjmowania (WMS)", "delivery_status": "partial",
			"supplier": "Firma", "supplier_nip": "0123456789",
			"order_date": "2026-12-19T00:00:00Z", "order_due_date": "2026-12-24T00:00:00Z",
			"expected_delivery_date": "2026-12-22T00:00:00Z", "warehouse_code": "M1",
			"line_no": float64(2), "item_code": "A", "item_name": "Blacha", "unit": "kg", "qty": "10.25",
			"base_qty": "1025", "received_qty": "4", "remaining_qty": "6.25",
			"net_price": "12.345678", "net_amount": "126.54", "gross_amount": "155.64", "currency": "PLN", "notes": "Pilne",
			"pz_qty": "4", "pz_count": float64(1), "pz_numbers": "PZ/1", "last_receipt_date": "2026-12-21T00:00:00Z",
			"invoiced_qty": "4", "invoiced_net_amount": "49.38", "invoiced_gross_amount": "60.74", "invoiced_currency": "PLN",
			"invoiced_net_amount_pln": "49.38", "invoiced_gross_amount_pln": "60.74",
			"fz_count": float64(1), "fz_numbers": "FZ/1", "fz_external_numbers": "FV/2026/1",
			"kpz_count": float64(1), "kpz_numbers": "KPZ/1", "kpz_qty_diff": "-1", "last_kpz_date": "2026-12-22T00:00:00Z",
			"kfz_count": float64(1), "kfz_numbers": "KFZ/1", "kfz_external_numbers": "FK/2026/1", "last_kfz_date": "2026-12-23T00:00:00Z",
			"kfz_qty_diff": "-1", "kfz_net_amount_diff": "-12.35", "kfz_gross_amount_diff": "-15.19",
			"kfz_net_amount_pln_diff": "-12.35", "kfz_gross_amount_pln_diff": "-15.19",
		},
		{
			"order_no": "ZD/2", "status": nil, "flag": nil, "delivery_status": "open",
			"supplier": nil, "supplier_nip": nil,
			"order_date": nil, "order_due_date": nil,
			"expected_delivery_date": nil, "warehouse_code": nil,
			"line_no": float64(1), "item_code": "B", "item_name": "Profil", "unit": nil, "qty": "5",
			"base_qty": nil, "received_qty": "0", "remaining_qty": "5",
			"net_price": nil, "net_amount": nil, "gross_amount": nil, "currency": nil, "notes": nil,
			"pz_qty": "0", "pz_count": float64(0), "pz_numbers": nil, "last_receipt_date": nil,
			"invoiced_qty": "0", "invoiced_net_amount": nil, "invoiced_gross_amount": nil, "invoiced_currency": nil,
			"invoiced_net_amount_pln": nil, "invoiced_gross_amount_pln": nil,
			"fz_count": float64(0), "fz_numbers": nil, "fz_external_numbers": nil,
			"kpz_count": float64(0), "kpz_numbers": nil, "kpz_qty_diff": "0", "last_kpz_date": nil,
			"kfz_count": float64(0), "kfz_numbers": nil, "kfz_external_numbers": nil, "last_kfz_date": nil,
			"kfz_qty_diff": "0", "kfz_net_amount_diff": nil, "kfz_gross_amount_diff": nil,
			"kfz_net_amount_pln_diff": nil, "kfz_gross_amount_pln_diff": nil,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected purchase order mapping: %s", payload)
	}
}

func TestPurchaseOrderRealizations(t *testing.T) {
	nexo, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer nexo.Close()
	orderDate := time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)
	pzDate := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	fzDate := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	kpzDate := time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)
	kfzDate := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	columns := []string{
		"order_no", "order_status", "order_flag", "order_date", "supplier", "supplier_nip",
		"order_line_no", "item_code", "item_name", "unit", "order_qty", "order_net_price", "order_net_amount", "order_currency",
		"pz_no", "pz_status", "pz_date", "pz_warehouse_code", "pz_line_no", "realized_qty", "pz_qty", "pz_base_qty",
		"fz_no", "fz_external_no", "fz_status", "fz_date", "fz_line_no",
		"fz_qty", "fz_base_qty", "fz_net_price", "fz_net_amount", "fz_gross_amount", "fz_currency",
		"fz_fx_rate", "fz_net_amount_pln", "fz_gross_amount_pln",
		"kpz_count", "kpz_numbers", "last_kpz_date", "kpz_qty_diff", "effective_pz_qty",
		"kfz_count", "kfz_numbers", "kfz_external_numbers", "last_kfz_date",
		"kfz_qty_diff", "kfz_net_amount_diff", "kfz_gross_amount_diff",
		"kfz_net_amount_pln_diff", "kfz_gross_amount_pln_diff",
		"effective_fz_qty", "effective_fz_net_amount", "effective_fz_gross_amount",
		"effective_fz_net_amount_pln", "effective_fz_gross_amount_pln",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("ZD 55/10/2026", "Do realizacji", "W trakcie przyjmowania (WMS)", orderDate, "Supplier", "1234567890",
			2, "BUT150NOV", "Butelka 150ml", "szt", "89760", "0.15", "13464", "EUR",
			"PZ 107/11/2026", "Przyjęty towar", pzDate, "MGS", 1, "35904", "53856", "53856",
			"FZ 95/11/2026", "4157950", "Przyjęty towar i odebrane usługi", fzDate, 1,
			"53856", "53856", "0.151", "8132.26", "8132.26", "EUR",
			"4.48", "36434.15", "36434.15",
			1, "KPZ 3/11/2026", kpzDate, "-100", "53756",
			1, "KFZ 2/12/2026", "128-2026-FK", kfzDate,
			"-100", "-15.10", "-15.10", "-67.65", "-67.65",
			"53756", "8117.16", "8117.16", "36366.50", "36366.50").
		AddRow("ZD 55/10/2026", "Do realizacji", "W trakcie przyjmowania (WMS)", orderDate, "Supplier", "1234567890",
			2, "BUT150NOV", "Butelka 150ml", "szt", "89760", "0.15", "13464", "EUR",
			"PZ 72/11/2026", "Przyjęty towar", pzDate, "MGS", 1, "53856", "53856", "53856",
			nil, nil, nil, nil, nil,
			nil, nil, nil, nil, nil, nil,
			nil, nil, nil,
			0, nil, nil, "0", "53856",
			0, nil, nil, nil,
			"0", nil, nil, nil, nil,
			nil, nil, nil, nil, nil)
	mock.ExpectQuery(`FROM ModelDanychContainer\.Dokumenty d_zd`).WillReturnRows(rows)
	gotRows, err := (Service{Nexo: nexo}).PurchaseOrderRealizations(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(gotRows)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0]["pz_no"] != "PZ 107/11/2026" || got[0]["realized_qty"] != "35904" ||
		got[0]["pz_qty"] != "53856" || got[0]["fz_no"] != "FZ 95/11/2026" || got[0]["fz_external_no"] != "4157950" ||
		got[0]["fz_net_amount_pln"] != "36434.15" || got[0]["kpz_numbers"] != "KPZ 3/11/2026" ||
		got[0]["effective_pz_qty"] != "53756" || got[0]["kfz_numbers"] != "KFZ 2/12/2026" ||
		got[0]["effective_fz_net_amount_pln"] != "36366.5" ||
		got[1]["fz_no"] != nil || got[1]["fz_qty"] != nil || got[1]["kpz_count"] != float64(0) ||
		got[1]["effective_pz_qty"] != "53856" || got[1]["effective_fz_qty"] != nil {
		t.Fatalf("unexpected realizations mapping: %s", payload)
	}
}

func TestPurchaseOrderCorrections(t *testing.T) {
	nexo, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer nexo.Close()
	corrDate := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	columns := []string{
		"correction_type", "correction_no", "correction_external_no", "correction_status", "correction_date",
		"supplier", "supplier_nip", "warehouse_code", "generated_from_trade_doc",
		"corrected_doc_type", "corrected_doc_no",
		"order_no", "order_line_no", "pz_no", "pz_line_no", "fz_no", "fz_external_no", "fz_line_no",
		"line_no", "item_code", "item_name", "unit", "reason",
		"qty_before", "qty_after", "qty_diff", "base_qty_after", "base_qty_diff",
		"net_price_before", "net_price_after", "net_price_diff",
		"net_amount_before", "net_amount_after", "net_amount_diff",
		"gross_amount_before", "gross_amount_after", "gross_amount_diff",
		"currency", "fx_rate",
		"net_amount_after_pln", "net_amount_diff_pln", "gross_amount_after_pln", "gross_amount_diff_pln",
		"notes",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("KPZ", "KPZ 2/11/2026", "P27675", "Przyjęty towar", corrDate,
			"MPI NutriPharma B.V.", nil, "MP", false,
			"PZ", "PZ 26/11/2026",
			"ZD 2/12/2025", 1, "PZ 26/11/2026", 1, "FZ 42/11/2026", "P27675", 1,
			1, "VCAPS 0", "Kapsułki size 0", "szt", "Pomyłka w cenie",
			"1500000", "1500000", "0", "1500000", "0",
			"3.3", "0.00303", "-3.29697",
			"4950000", "4545", "-4945455",
			"4950000", "4545", "-4945455",
			"EUR", "4.3925",
			"19963.91", "-21722911.09", "19963.91", "-21722911.09",
			nil).
		AddRow("KFZ", "KFK 1/11/2026", "FSK/1", nil, nil,
			nil, nil, nil, false,
			"FZ", "FK 124/11/2026",
			nil, nil, nil, nil, "FK 124/11/2026", "FS/1", 2,
			2, nil, nil, nil, nil,
			"1", "1", "0", "1", "0",
			"614.25", "590", "-24.25",
			"614.25", "590", "-24.25",
			"755.53", "725.70", "-29.83",
			"PLN", "1",
			"590", "-24.25", "725.70", "-29.83",
			"Korekta ceny")
	mock.ExpectQuery(`FROM corr_base cb`).WillReturnRows(rows)
	gotRows, err := (Service{Nexo: nexo}).PurchaseOrderCorrections(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(gotRows)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0]["correction_type"] != "KPZ" || got[0]["correction_no"] != "KPZ 2/11/2026" ||
		got[0]["order_no"] != "ZD 2/12/2025" || got[0]["fz_no"] != "FZ 42/11/2026" || got[0]["generated_from_trade_doc"] != false ||
		got[1]["correction_type"] != "KFZ" || got[1]["order_no"] != nil || got[1]["item_code"] != nil ||
		got[1]["net_amount_diff_pln"] != "-24.25" {
		t.Fatalf("unexpected corrections mapping: %s", payload)
	}
}

func TestItems(t *testing.T) {
	nexo, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer nexo.Close()
	columns := []string{
		"item_code", "item_name", "material_group", "item_type", "unit", "buyer",
		"default_supplier", "lead_time_days", "supplier_avg_lead_time_days",
		"supplier_price", "net_price", "gross_price", "warehouse_code",
		"min_qty", "max_qty", "qty", "reserved_qty", "available_qty",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("A", "Blacha", "Metal", "Towar", "kg", "Kamil Żabicki", "Firma", 3, []byte("2.5"),
			[]byte("9.123456"), "10", "12.3", "M1", "0", "50", "25", "5", "20").
		AddRow("B", "Profil", nil, "Towar", nil, nil, nil, nil, nil,
			nil, nil, nil, nil, nil, nil, nil, nil, nil)
	mock.ExpectQuery(`FROM ModelDanychContainer\.Asortymenty`).WillReturnRows(rows)
	items, err := (Service{Nexo: nexo}).Items(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(items)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{"item_code": "A", "item_name": "Blacha", "material_group": "Metal", "item_type": "Towar", "unit": "kg", "buyer": "Kamil Żabicki",
			"default_supplier": "Firma", "lead_time_days": float64(3), "supplier_avg_lead_time_days": "2.5",
			"supplier_price": "9.123456", "net_price": "10", "gross_price": "12.3", "warehouse_code": "M1",
			"min_qty": "0", "max_qty": "50", "qty": "25", "reserved_qty": "5", "available_qty": "20"},
		{"item_code": "B", "item_name": "Profil", "item_type": "Towar"},
	}
	for _, key := range columns {
		if _, ok := want[1][key]; !ok {
			want[1][key] = nil
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected item mapping: %s", payload)
	}
}

func TestItemUnits(t *testing.T) {
	nexo, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer nexo.Close()
	columns := []string{
		"item_code", "item_name", "unit", "unit_name", "base_unit",
		"is_base", "is_purchase_default", "is_sales_default", "is_warehouse_default",
		"precision", "barcode", "unit_qty", "base_qty", "to_base_factor", "conversion_source",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("MAT-01", "Surowiec A", "kg", "Kilogram", "kg", true, false, true, true, 6, nil, "1", "1", "1", "base").
		AddRow("MAT-01", "Surowiec A", "szt", "Sztuka", "kg", false, true, false, false, 4, "5901234567890", "1", "25", "25", "item").
		AddRow("MAT-01", "Surowiec A", "g", "Gram", "kg", false, false, false, false, 4, nil, "1000", "1", "0.001", "global").
		AddRow("MAT-02", "Surowiec B", "op", nil, "kg", false, false, false, false, nil, nil, nil, nil, nil, "none")
	mock.ExpectQuery(`FROM ModelDanychContainer\.PrzelicznikiJednostekMiarAsortymentu`).WillReturnRows(rows)
	units, err := (Service{Nexo: nexo}).ItemUnits(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(units)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{
			"item_code": "MAT-01", "item_name": "Surowiec A", "unit": "kg", "unit_name": "Kilogram", "base_unit": "kg",
			"is_base": true, "is_purchase_default": false, "is_sales_default": true, "is_warehouse_default": true,
			"precision": float64(6), "barcode": nil, "unit_qty": "1", "base_qty": "1", "to_base_factor": "1", "conversion_source": "base",
		},
		{
			"item_code": "MAT-01", "item_name": "Surowiec A", "unit": "szt", "unit_name": "Sztuka", "base_unit": "kg",
			"is_base": false, "is_purchase_default": true, "is_sales_default": false, "is_warehouse_default": false,
			"precision": float64(4), "barcode": "5901234567890", "unit_qty": "1", "base_qty": "25", "to_base_factor": "25", "conversion_source": "item",
		},
		{
			"item_code": "MAT-01", "item_name": "Surowiec A", "unit": "g", "unit_name": "Gram", "base_unit": "kg",
			"is_base": false, "is_purchase_default": false, "is_sales_default": false, "is_warehouse_default": false,
			"precision": float64(4), "barcode": nil, "unit_qty": "1000", "base_qty": "1", "to_base_factor": "0.001", "conversion_source": "global",
		},
		{
			"item_code": "MAT-02", "item_name": "Surowiec B", "unit": "op", "unit_name": nil, "base_unit": "kg",
			"is_base": false, "is_purchase_default": false, "is_sales_default": false, "is_warehouse_default": false,
			"precision": nil, "barcode": nil, "unit_qty": nil, "base_qty": nil, "to_base_factor": nil, "conversion_source": "none",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected item units mapping: %s", payload)
	}
}

func TestWMSLotsMapping(t *testing.T) {
	wms, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer wms.Close()
	exp := time.Date(2028, 12, 8, 0, 0, 0, 0, time.UTC)
	columns := []string{
		"batch_id", "item_code", "item_name", "material_group", "item_type", "unit",
		"warehouse_code", "warehouse_name", "lot_number", "expiry_date", "qc_status",
		"qty", "reserved_qty", "available_qty",
		"location_count", "locations", "has_blocked_location",
	}
	rows := sqlmock.NewRows(columns).
		AddRow(101, "MAT-01", "Surowiec A", "Surowce", "Towar", "kg",
			"MGS", "Magazyn Surowców", "LOT-2026-01", exp, "released",
			[]byte("125.50000"), []byte("25.50000"), []byte("100.00000"),
			2, "A00-01-0-01, C01-00-2-01", false).
		AddRow(1, "MAT-02", "Opakowanie B", nil, nil, "szt",
			"MKJ", "Magazyn Kontroli Jakości", nil, nil, "pending_qc",
			"10", "15", "0",
			1, nil, true)
	mock.ExpectQuery(`FROM products_localizations pl`).WillReturnRows(rows)
	lots, err := (Service{WMS: wms}).WMSLots(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(lots)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{
			"batch_id": float64(101), "item_code": "MAT-01", "item_name": "Surowiec A",
			"material_group": "Surowce", "item_type": "Towar", "unit": "kg",
			"warehouse_code": "MGS", "warehouse_name": "Magazyn Surowców",
			"lot_number": "LOT-2026-01", "expiry_date": "2028-12-08T00:00:00Z", "qc_status": "released",
			"qty": "125.5", "reserved_qty": "25.5", "available_qty": "100",
			"location_count": float64(2), "locations": "A00-01-0-01, C01-00-2-01", "has_blocked_location": false,
		},
		{
			"batch_id": float64(1), "item_code": "MAT-02", "item_name": "Opakowanie B",
			"material_group": nil, "item_type": nil, "unit": "szt",
			"warehouse_code": "MKJ", "warehouse_name": "Magazyn Kontroli Jakości",
			"lot_number": nil, "expiry_date": nil, "qc_status": "pending_qc",
			"qty": "10", "reserved_qty": "15", "available_qty": "0",
			"location_count": float64(1), "locations": nil, "has_blocked_location": true,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected WMS lots mapping: %s", payload)
	}
}

func TestProductionOrderTraceabilityMapping(t *testing.T) {
	wms, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer wms.Close()
	orderStart := time.Date(2026, 12, 29, 11, 44, 53, 0, time.UTC)
	orderEnd := time.Date(2026, 12, 29, 17, 32, 53, 0, time.UTC)
	opStart := time.Date(2026, 12, 29, 11, 44, 53, 0, time.UTC)
	opEnd := time.Date(2026, 12, 29, 17, 23, 20, 0, time.UTC)
	txDate := time.Date(2026, 12, 29, 17, 22, 52, 0, time.UTC)
	inExp := time.Date(2031, 5, 18, 0, 0, 0, 0, time.UTC)
	outExp := time.Date(2028, 12, 29, 0, 0, 0, 0, time.UTC)
	columns := []string{
		"order_id", "order_public_id", "order_no", "plan_no", "order_type", "order_status",
		"order_start_date", "order_end_date",
		"final_product_code", "final_product_name", "final_product_qty", "final_product_unit",
		"final_batch_id", "final_batch_no",
		"order_operation_id", "operation_sequence", "operation_code", "operation_name", "operation_status",
		"operation_start_date", "operation_end_date",
		"transaction_id", "transaction_date_utc", "direction", "movement_type", "is_final_product",
		"bom_id", "output_bom_id", "planned_qty",
		"item_code", "item_name", "material_group", "item_type", "unit",
		"batch_id", "lot_number", "expiry_date", "qty",
		"warehouse_code", "warehouse_name",
		"settlement_sequence", "is_settled", "without_document", "wms_doc_no", "erp_doc_no",
		"output_item_code", "output_item_name", "output_batch_id", "output_lot_number", "output_expiry_date",
	}
	rows := sqlmock.NewRows(columns).
		AddRow(
			724, "730ef253-8ce8-42df-b477-1af690bfb68a", "417/26/ZP", nil, "Produkcja własna", "finished",
			orderStart, orderEnd,
			"COLSK", "Colladrop Skin", []byte("300.00000"), "szt",
			35404, "COLSK/29122026543",
			1794, "0010", "M", "Przygotowanie mieszaniny", "finished",
			opStart, opEnd,
			17839, txDate, "input", "material", false,
			10368, 10360, []byte("56.83000"),
			"VER", "Verisol", "Surowce", "Towar", "kg",
			13183, "8626168", inExp, []byte("38.07000"),
			"MGP", "Magazyn Produkcji",
			1, true, false, "419/MES/12/2026", "RW 970/12/2026",
			"COLSKP", "Colladrop Skin półprodukt", 35425, "COLSKP/29122026445", outExp,
		).
		AddRow(
			724, "730ef253-8ce8-42df-b477-1af690bfb68a", "417/26/ZP", nil, "Produkcja własna", "finished",
			orderStart, orderEnd,
			"COLSK", "Colladrop Skin", []byte("300.00000"), "szt",
			35404, "COLSK/29122026543",
			1792, "0030", "S", "Saszetkowanie", "finished",
			opStart, opEnd,
			17859, txDate, "output", "product", true,
			10358, nil, []byte("300.00000"),
			"COLSK", "Colladrop Skin", "Wyroby gotowe", "Towar", "szt",
			35404, "COLSK/29122026543", outExp, []byte("300.00000"),
			"MGP", "Magazyn Produkcji",
			2, true, false, "421/MES/12/2026", "PW 1056/12/2026",
			nil, nil, nil, nil, nil,
		).
		AddRow(
			713, "11111111-1111-1111-1111-111111111111", "411/26/ZP", "P/12/2026", nil, "inproduction",
			orderStart, nil,
			"FG-02", "Wyrób B", nil, nil,
			nil, nil,
			1800, "0010", "M", "Mieszanie", "ongoing",
			opStart, nil,
			17900, txDate, "input", "semi_finished", false,
			10400, 10399, nil,
			"SF-01", "Półprodukt B", nil, nil, "kg",
			nil, nil, nil, "12.500",
			"MGP", "Magazyn Produkcji",
			1, false, false, nil, nil,
			"FG-02", "Wyrób B", nil, nil, nil,
		)
	mock.ExpectQuery(`FROM production_order_operation_transactions AS t`).WillReturnRows(rows)
	trace, err := (Service{WMS: wms}).ProductionOrderTraceability(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(trace)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{
			"order_id": float64(724), "order_public_id": "730ef253-8ce8-42df-b477-1af690bfb68a", "order_no": "417/26/ZP",
			"plan_no": nil, "order_type": "Produkcja własna", "order_status": "finished",
			"order_start_date": "2026-12-29T11:44:53Z", "order_end_date": "2026-12-29T17:32:53Z",
			"final_product_code": "COLSK", "final_product_name": "Colladrop Skin", "final_product_qty": "300", "final_product_unit": "szt",
			"final_batch_id": float64(35404), "final_batch_no": "COLSK/29122026543",
			"order_operation_id": float64(1794), "operation_sequence": "0010", "operation_code": "M",
			"operation_name": "Przygotowanie mieszaniny", "operation_status": "finished",
			"operation_start_date": "2026-12-29T11:44:53Z", "operation_end_date": "2026-12-29T17:23:20Z",
			"transaction_id": float64(17839), "transaction_date_utc": "2026-12-29T17:22:52Z",
			"direction": "input", "movement_type": "material", "is_final_product": false,
			"bom_id": float64(10368), "output_bom_id": float64(10360), "planned_qty": "56.83",
			"item_code": "VER", "item_name": "Verisol", "material_group": "Surowce", "item_type": "Towar", "unit": "kg",
			"batch_id": float64(13183), "lot_number": "8626168", "expiry_date": "2031-05-18T00:00:00Z", "qty": "38.07",
			"warehouse_code": "MGP", "warehouse_name": "Magazyn Produkcji",
			"settlement_sequence": float64(1), "is_settled": true, "without_document": false,
			"wms_doc_no": "419/MES/12/2026", "erp_doc_no": "RW 970/12/2026",
			"output_item_code": "COLSKP", "output_item_name": "Colladrop Skin półprodukt",
			"output_batch_id": float64(35425), "output_lot_number": "COLSKP/29122026445", "output_expiry_date": "2028-12-29T00:00:00Z",
		},
		{
			"order_id": float64(724), "order_public_id": "730ef253-8ce8-42df-b477-1af690bfb68a", "order_no": "417/26/ZP",
			"plan_no": nil, "order_type": "Produkcja własna", "order_status": "finished",
			"order_start_date": "2026-12-29T11:44:53Z", "order_end_date": "2026-12-29T17:32:53Z",
			"final_product_code": "COLSK", "final_product_name": "Colladrop Skin", "final_product_qty": "300", "final_product_unit": "szt",
			"final_batch_id": float64(35404), "final_batch_no": "COLSK/29122026543",
			"order_operation_id": float64(1792), "operation_sequence": "0030", "operation_code": "S",
			"operation_name": "Saszetkowanie", "operation_status": "finished",
			"operation_start_date": "2026-12-29T11:44:53Z", "operation_end_date": "2026-12-29T17:23:20Z",
			"transaction_id": float64(17859), "transaction_date_utc": "2026-12-29T17:22:52Z",
			"direction": "output", "movement_type": "product", "is_final_product": true,
			"bom_id": float64(10358), "output_bom_id": nil, "planned_qty": "300",
			"item_code": "COLSK", "item_name": "Colladrop Skin", "material_group": "Wyroby gotowe", "item_type": "Towar", "unit": "szt",
			"batch_id": float64(35404), "lot_number": "COLSK/29122026543", "expiry_date": "2028-12-29T00:00:00Z", "qty": "300",
			"warehouse_code": "MGP", "warehouse_name": "Magazyn Produkcji",
			"settlement_sequence": float64(2), "is_settled": true, "without_document": false,
			"wms_doc_no": "421/MES/12/2026", "erp_doc_no": "PW 1056/12/2026",
			"output_item_code": nil, "output_item_name": nil,
			"output_batch_id": nil, "output_lot_number": nil, "output_expiry_date": nil,
		},
		{
			"order_id": float64(713), "order_public_id": "11111111-1111-1111-1111-111111111111", "order_no": "411/26/ZP",
			"plan_no": "P/12/2026", "order_type": nil, "order_status": "inproduction",
			"order_start_date": "2026-12-29T11:44:53Z", "order_end_date": nil,
			"final_product_code": "FG-02", "final_product_name": "Wyrób B", "final_product_qty": nil, "final_product_unit": nil,
			"final_batch_id": nil, "final_batch_no": nil,
			"order_operation_id": float64(1800), "operation_sequence": "0010", "operation_code": "M",
			"operation_name": "Mieszanie", "operation_status": "ongoing",
			"operation_start_date": "2026-12-29T11:44:53Z", "operation_end_date": nil,
			"transaction_id": float64(17900), "transaction_date_utc": "2026-12-29T17:22:52Z",
			"direction": "input", "movement_type": "semi_finished", "is_final_product": false,
			"bom_id": float64(10400), "output_bom_id": float64(10399), "planned_qty": nil,
			"item_code": "SF-01", "item_name": "Półprodukt B", "material_group": nil, "item_type": nil, "unit": "kg",
			"batch_id": nil, "lot_number": nil, "expiry_date": nil, "qty": "12.5",
			"warehouse_code": "MGP", "warehouse_name": "Magazyn Produkcji",
			"settlement_sequence": float64(1), "is_settled": false, "without_document": false,
			"wms_doc_no": nil, "erp_doc_no": nil,
			"output_item_code": "FG-02", "output_item_name": "Wyrób B",
			"output_batch_id": nil, "output_lot_number": nil, "output_expiry_date": nil,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected production order traceability mapping: %s", payload)
	}
}

func TestWMSMovementsMapping(t *testing.T) {
	wms, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer wms.Close()
	dt1 := time.Date(2026, 12, 30, 8, 15, 0, 0, time.UTC)
	dt2 := time.Date(2026, 12, 29, 17, 22, 52, 0, time.UTC)
	exp := time.Date(2028, 5, 18, 0, 0, 0, 0, time.UTC)
	columns := []string{
		"movement_id", "movement_date_utc", "direction", "movement_type", "wms_module",
		"document_id", "wms_doc_no", "base_doc_no", "reference_no", "erp_doc_no", "production_order_no",
		"item_code", "item_name", "material_group", "item_type", "unit",
		"batch_id", "lot_number", "expiry_date", "qty",
		"from_warehouse_code", "from_warehouse_name", "from_location", "from_qc_status",
		"to_warehouse_code", "to_warehouse_name", "to_location", "to_qc_status",
		"is_cross_warehouse",
		"contractor_code", "contractor_name", "contractor_nip",
	}
	rows := sqlmock.NewRows(columns).
		AddRow(
			1001, dt1, "in", "receipt", "receipt",
			500, "ZD 275/12/2026", "ZD 275/12/2026", nil, "PZ 258/12/2026", nil,
			"KCAH", "Surowiec K", "Surowce", "Towar", "kg",
			11200, "2AX2604018", exp, []byte("175.00000"),
			nil, nil, nil, nil,
			"MP", "Magazyn Przyjęć", "BUF-01-BRAMY", "receiving",
			false,
			"DOST01", "Dostawca Sp. z o.o.", "1234567890",
		).
		AddRow(
			1002, dt1, "transfer", "transfer", "quick_transfers",
			501, "5164/QZZL/WMS/12/2026", nil, nil, "MP 5799/12/2026; MW 5799/12/2026", nil,
			"KCAH", "Surowiec K", "Surowce", "Towar", "kg",
			11200, "2AX2604018", exp, []byte("13.36000"),
			"MKJ", "Magazyn Kontroli Jakości", "KJ-01", "pending_qc",
			"MGS", "Magazyn Surowców", "Z-01-0-02", "released",
			true,
			nil, nil, nil,
		).
		AddRow(
			1003, dt2, "out", "production_issue", "picking",
			502, "419/MES/12/2026", nil, nil, "RW 970/12/2026", "417/26/ZP",
			"VER", "Verisol", nil, "Towar", "kg",
			13183, "8626168", nil, []byte("38.07000"),
			"MGP", "Magazyn Produkcji", "Maszyna-1", "released",
			nil, nil, nil, nil,
			false,
			nil, nil, nil,
		)
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	toExcl := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`FROM documents_packed_positions AS dpp`).
		WithArgs(
			sql.Named("include_staging", false),
			sql.Named("from", sql.NullTime{Time: from, Valid: true}),
			sql.Named("to", sql.NullTime{Time: toExcl, Valid: true}),
		).
		WillReturnRows(rows)
	movements, err := (Service{WMS: wms}).WMSMovements(context.Background(), WMSMovementsFilter{
		From:        &from,
		ToExclusive: &toExcl,
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(movements)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{
			"movement_id": float64(1001), "movement_date_utc": "2026-12-30T08:15:00Z",
			"direction": "in", "movement_type": "receipt", "wms_module": "receipt",
			"document_id": float64(500), "wms_doc_no": "ZD 275/12/2026", "base_doc_no": "ZD 275/12/2026",
			"reference_no": nil, "erp_doc_no": "PZ 258/12/2026", "production_order_no": nil,
			"item_code": "KCAH", "item_name": "Surowiec K", "material_group": "Surowce", "item_type": "Towar", "unit": "kg",
			"batch_id": float64(11200), "lot_number": "2AX2604018", "expiry_date": "2028-05-18T00:00:00Z", "qty": "175",
			"from_warehouse_code": nil, "from_warehouse_name": nil, "from_location": nil, "from_qc_status": nil,
			"to_warehouse_code": "MP", "to_warehouse_name": "Magazyn Przyjęć", "to_location": "BUF-01-BRAMY", "to_qc_status": "receiving",
			"is_cross_warehouse": false,
			"contractor_code": "DOST01", "contractor_name": "Dostawca Sp. z o.o.", "contractor_nip": "1234567890",
		},
		{
			"movement_id": float64(1002), "movement_date_utc": "2026-12-30T08:15:00Z",
			"direction": "transfer", "movement_type": "transfer", "wms_module": "quick_transfers",
			"document_id": float64(501), "wms_doc_no": "5164/QZZL/WMS/12/2026", "base_doc_no": nil,
			"reference_no": nil, "erp_doc_no": "MP 5799/12/2026; MW 5799/12/2026", "production_order_no": nil,
			"item_code": "KCAH", "item_name": "Surowiec K", "material_group": "Surowce", "item_type": "Towar", "unit": "kg",
			"batch_id": float64(11200), "lot_number": "2AX2604018", "expiry_date": "2028-05-18T00:00:00Z", "qty": "13.36",
			"from_warehouse_code": "MKJ", "from_warehouse_name": "Magazyn Kontroli Jakości", "from_location": "KJ-01", "from_qc_status": "pending_qc",
			"to_warehouse_code": "MGS", "to_warehouse_name": "Magazyn Surowców", "to_location": "Z-01-0-02", "to_qc_status": "released",
			"is_cross_warehouse": true,
			"contractor_code": nil, "contractor_name": nil, "contractor_nip": nil,
		},
		{
			"movement_id": float64(1003), "movement_date_utc": "2026-12-29T17:22:52Z",
			"direction": "out", "movement_type": "production_issue", "wms_module": "picking",
			"document_id": float64(502), "wms_doc_no": "419/MES/12/2026", "base_doc_no": nil,
			"reference_no": nil, "erp_doc_no": "RW 970/12/2026", "production_order_no": "417/26/ZP",
			"item_code": "VER", "item_name": "Verisol", "material_group": nil, "item_type": "Towar", "unit": "kg",
			"batch_id": float64(13183), "lot_number": "8626168", "expiry_date": nil, "qty": "38.07",
			"from_warehouse_code": "MGP", "from_warehouse_name": "Magazyn Produkcji", "from_location": "Maszyna-1", "from_qc_status": "released",
			"to_warehouse_code": nil, "to_warehouse_name": nil, "to_location": nil, "to_qc_status": nil,
			"is_cross_warehouse": false,
			"contractor_code": nil, "contractor_name": nil, "contractor_nip": nil,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected WMS movements mapping: %s", payload)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
