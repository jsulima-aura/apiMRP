package mrp

import (
	"context"
	"database/sql"
	_ "embed"
)

//go:embed sql/bom.sql
var bomSQL string

//go:embed sql/production_orders.sql
var productionSQL string

//go:embed sql/stock.sql
var stockSQL string

//go:embed sql/purchase_orders.sql
var purchaseSQL string

type Service struct {
	WMS, Nexo *sql.DB
}

func (s Service) BOM(ctx context.Context) ([]BOM, error) {
	return query(ctx, s.WMS, bomSQL, func(r *sql.Rows, b *BOM) error {
		return r.Scan(&b.ItemCode, &b.ComponentCode, &b.Qty, &b.Approved)
	})
}

func (s Service) ProductionOrders(ctx context.Context) ([]ProductionOrder, error) {
	return query(ctx, s.WMS, productionSQL, func(r *sql.Rows, o *ProductionOrder) error {
		return r.Scan(&o.OrderNo, &o.ItemCode, &o.Qty)
	})
}

func (s Service) Stock(ctx context.Context) ([]Stock, error) {
	return query(ctx, s.WMS, stockSQL, func(r *sql.Rows, i *Stock) error {
		return r.Scan(&i.ItemCode, &i.Qty, &i.MinQty, &i.MaxQty)
	})
}

func (s Service) PurchaseOrders(ctx context.Context) ([]PurchaseOrder, error) {
	return query(ctx, s.Nexo, purchaseSQL, func(r *sql.Rows, o *PurchaseOrder) error {
		return r.Scan(&o.OrderNo, &o.ItemCode, &o.Supplier, &o.Qty, &o.OrderDate, &o.ExpectedDeliveryDate)
	})
}

func query[T any](ctx context.Context, pool *sql.DB, statement string, scan func(*sql.Rows, *T) error) ([]T, error) {
	rows, err := pool.QueryContext(ctx, statement)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]T, 0)
	for rows.Next() {
		var item T
		if err := scan(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
