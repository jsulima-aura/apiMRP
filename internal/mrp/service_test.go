package mrp

import (
	"context"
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
		"recipe_id", "recipe_name", "revision", "is_last_revision", "approved", "archived",
		"deleted_at_utc", "item_code", "item_name", "base_qty", "base_unit", "bom_line_id",
		"operation_id", "output_bom_line_id", "component_type", "component_code", "component_name",
		"qty", "unit", "qty_type",
	}).AddRow(12, "R", 3, true, false, false, nil, nil, nil, nil, nil,
		23, 45, nil, "SemiFinishedProduct", "S1", "Profil", "1.125", "kg", "Fixed")
	mock.ExpectQuery(`FROM production_recipes`).WillReturnRows(rows)
	items, err := (Service{WMS: wms}).BOM(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Approved || !items[0].IsLastRevision || items[0].BaseQty.Valid ||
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
	rows := sqlmock.NewRows([]string{
		"order_no", "plan_public_id", "item_code", "item_name", "unit", "bom_type", "qty",
	}).AddRow("P1", "001", "M1", "Blacha", "kg", "Material", []byte("123.456789"))
	mock.ExpectQuery(`FROM production_plans`).WillReturnRows(rows)
	orders, err := (Service{WMS: wms}).ProductionOrders(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(orders)
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) != `[{"order_no":"P1","plan_public_id":"001","item_code":"M1","item_name":"Blacha","unit":"kg","bom_type":"Material","qty":"123.456789"}]` {
		t.Fatalf("unexpected demand: %s", payload)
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
	rows := sqlmock.NewRows([]string{
		"order_no", "status", "supplier", "supplier_nip", "order_date", "order_due_date",
		"expected_delivery_date", "warehouse_code", "line_no", "item_code", "item_name",
		"qty", "base_qty", "received_qty", "remaining_qty", "net_price", "notes",
	}).
		AddRow("ZD/1", "Otwarte", "Firma", "0123456789", issued, due, delivery, "M1",
			2, "A", "Blacha", []byte("10.25"), "1025", "4", "6.25", "12.345678", "Pilne").
		AddRow("ZD/2", nil, nil, nil, nil, nil, nil, nil,
			1, "B", "Profil", "5", nil, "0", "5", nil, nil)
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
			"order_no": "ZD/1", "status": "Otwarte", "supplier": "Firma", "supplier_nip": "0123456789",
			"order_date": "2026-12-19T00:00:00Z", "order_due_date": "2026-12-24T00:00:00Z",
			"expected_delivery_date": "2026-12-22T00:00:00Z", "warehouse_code": "M1",
			"line_no": float64(2), "item_code": "A", "item_name": "Blacha", "qty": "10.25",
			"base_qty": "1025", "received_qty": "4", "remaining_qty": "6.25", "net_price": "12.345678", "notes": "Pilne",
		},
		{
			"order_no": "ZD/2", "status": nil, "supplier": nil, "supplier_nip": nil,
			"order_date": nil, "order_due_date": nil,
			"expected_delivery_date": nil, "warehouse_code": nil,
			"line_no": float64(1), "item_code": "B", "item_name": "Profil", "qty": "5",
			"base_qty": nil, "received_qty": "0", "remaining_qty": "5", "net_price": nil, "notes": nil,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected purchase order mapping: %s", payload)
	}
}

func TestItems(t *testing.T) {
	nexo, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer nexo.Close()
	columns := []string{
		"item_code", "item_name", "material_group", "item_type", "unit",
		"default_supplier", "lead_time_days", "supplier_avg_lead_time_days",
		"supplier_price", "net_price", "gross_price", "warehouse_code",
		"min_qty", "max_qty", "qty", "reserved_qty", "available_qty",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("A", "Blacha", "Metal", "Towar", "kg", "Firma", 3, []byte("2.5"),
			[]byte("9.123456"), "10", "12.3", "M1", "0", "50", "25", "5", "20").
		AddRow("B", "Profil", nil, "Towar", nil, nil, nil, nil,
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
		{"item_code": "A", "item_name": "Blacha", "material_group": "Metal", "item_type": "Towar", "unit": "kg",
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
