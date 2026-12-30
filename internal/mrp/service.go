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

//go:embed sql/production_order_statuses.sql
var productionStatusesSQL string

//go:embed sql/production_order_traceability.sql
var productionTraceabilitySQL string

//go:embed sql/suppliers.sql
var suppliersSQL string

//go:embed sql/stock.sql
var stockSQL string

//go:embed sql/wms_lots.sql
var wmsLotsSQL string

//go:embed sql/wms_movements.sql
var wmsMovementsSQL string

//go:embed sql/items.sql
var itemsSQL string

//go:embed sql/item_units.sql
var itemUnitsSQL string

//go:embed sql/lots.sql
var lotsSQL string

//go:embed sql/purchase_orders.sql
var purchaseSQL string

//go:embed sql/purchase_order_realizations.sql
var purchaseRealizationsSQL string

//go:embed sql/purchase_order_corrections.sql
var purchaseCorrectionsSQL string

type Service struct {
	WMS, Nexo *sql.DB
}

func (s Service) BOM(ctx context.Context) ([]BOM, error) {
	return query(ctx, s.WMS, bomSQL, func(r *sql.Rows, b *BOM) error {
		return r.Scan(
			&b.RecipeID, &b.RecipeName, &b.Revision, &b.IsLastRevision, &b.IsDefault, &b.Status, &b.Approved,
			&b.Archived, &b.DeletedAtUTC, &b.ItemCode, &b.ItemName, &b.BaseQty, &b.BaseUnit,
			&b.BOMLineID, &b.OperationID, &b.OutputBOMLineID, &b.ComponentType,
			&b.ComponentCode, &b.ComponentName, &b.Qty, &b.Unit, &b.QtyType,
		)
	})
}

func (s Service) ProductionOrders(ctx context.Context) ([]ProductionOrder, error) {
	return query(ctx, s.WMS, productionSQL, func(r *sql.Rows, o *ProductionOrder) error {
		return r.Scan(
			&o.SourceType, &o.OrderNo, &o.OrderPublicID, &o.PlanNo, &o.OrderType, &o.PlanPublicID, &o.PositionID, &o.Status,
			&o.PlannedStartDate, &o.PlannedEndDate, &o.DeadlineDate,
			&o.ProductCode, &o.ProductName, &o.ProductQty, &o.ProductUnit, &o.BatchNo,
			&o.ItemCode, &o.ItemName, &o.Unit, &o.BOMType,
			&o.Qty, &o.IssuedQty, &o.RemainingQty,
		)
	})
}

func (s Service) ProductionOrderStatuses(ctx context.Context) ([]ProductionOrderStatus, error) {
	return query(ctx, s.WMS, productionStatusesSQL, func(r *sql.Rows, o *ProductionOrderStatus) error {
		return r.Scan(
			&o.OrderID, &o.OrderPublicID, &o.OrderNo, &o.PlanNo, &o.PlanPublicID, &o.OrderType, &o.Status,
			&o.PlannedStartDate, &o.PlannedEndDate, &o.DeadlineDate, &o.ActualStartDate, &o.ActualEndDate,
			&o.ProductCode, &o.ProductName, &o.ProductQty, &o.ProductUnit, &o.BatchNo, &o.UpdatedAtUTC,
		)
	})
}

func (s Service) ProductionOrderTraceability(ctx context.Context) ([]ProductionOrderTraceability, error) {
	return query(ctx, s.WMS, productionTraceabilitySQL, func(r *sql.Rows, t *ProductionOrderTraceability) error {
		return r.Scan(
			&t.OrderID, &t.OrderPublicID, &t.OrderNo, &t.PlanNo, &t.OrderType, &t.OrderStatus,
			&t.OrderStartDate, &t.OrderEndDate,
			&t.FinalProductCode, &t.FinalProductName, &t.FinalProductQty, &t.FinalProductUnit,
			&t.FinalBatchID, &t.FinalBatchNo,
			&t.OrderOperationID, &t.OperationSequence, &t.OperationCode, &t.OperationName, &t.OperationStatus,
			&t.OperationStartDate, &t.OperationEndDate,
			&t.TransactionID, &t.TransactionDateUTC, &t.Direction, &t.MovementType, &t.IsFinalProduct,
			&t.BOMID, &t.OutputBOMID, &t.PlannedQty,
			&t.ItemCode, &t.ItemName, &t.MaterialGroup, &t.ItemType, &t.Unit,
			&t.BatchID, &t.LotNumber, &t.ExpiryDate, &t.Qty,
			&t.WarehouseCode, &t.WarehouseName,
			&t.SettlementSequence, &t.IsSettled, &t.WithoutDocument, &t.WMSDocNo, &t.ERPDocNo,
			&t.OutputItemCode, &t.OutputItemName, &t.OutputBatchID, &t.OutputLotNumber, &t.OutputExpiryDate,
		)
	})
}

func (s Service) Suppliers(ctx context.Context) ([]Supplier, error) {
	return query(ctx, s.Nexo, suppliersSQL, func(r *sql.Rows, p *Supplier) error {
		return r.Scan(
			&p.SupplierID, &p.ShortName, &p.Name, &p.NIP, &p.NIPEU, &p.EUTaxpayer, &p.REGON, &p.KRS, &p.Active, &p.Notes,
			&p.Email, &p.Emails, &p.Phone, &p.Phones, &p.Website,
			&p.Street, &p.PostalCode, &p.City, &p.Country, &p.CountryCode, &p.AddressFull,
			&p.Groups, &p.Tags, &p.Flag, &p.DeliveryQuality, &p.AvgLeadTimeDays, &p.SuppliedItemsCount, &p.PaymentTermsDays,
		)
	})
}

func (s Service) Stock(ctx context.Context) ([]Stock, error) {
	return query(ctx, s.WMS, stockSQL, func(r *sql.Rows, i *Stock) error {
		return r.Scan(&i.ItemCode, &i.Qty, &i.MinQty, &i.MaxQty)
	})
}

func (s Service) WMSLots(ctx context.Context) ([]WMSLot, error) {
	return query(ctx, s.WMS, wmsLotsSQL, func(r *sql.Rows, l *WMSLot) error {
		return r.Scan(
			&l.BatchID, &l.ItemCode, &l.ItemName, &l.MaterialGroup, &l.ItemType, &l.Unit,
			&l.WarehouseCode, &l.WarehouseName, &l.LotNumber, &l.ExpiryDate, &l.QCStatus,
			&l.Qty, &l.ReservedQty, &l.AvailableQty,
			&l.LocationCount, &l.Locations, &l.HasBlockedLoc,
		)
	})
}

func (s Service) WMSMovements(ctx context.Context, filter WMSMovementsFilter) ([]WMSMovement, error) {
	var fromArg, toArg sql.NullTime
	if filter.From != nil {
		fromArg = sql.NullTime{Time: *filter.From, Valid: true}
	}
	if filter.ToExclusive != nil {
		toArg = sql.NullTime{Time: *filter.ToExclusive, Valid: true}
	}
	return query(ctx, s.WMS, wmsMovementsSQL, func(r *sql.Rows, m *WMSMovement) error {
		return r.Scan(
			&m.MovementID, &m.MovementDateUTC, &m.Direction, &m.MovementType, &m.WMSModule,
			&m.DocumentID, &m.WMSDocNo, &m.BaseDocNo, &m.ReferenceNo, &m.ERPDocNo, &m.ProductionOrderNo,
			&m.ItemCode, &m.ItemName, &m.MaterialGroup, &m.ItemType, &m.Unit,
			&m.BatchID, &m.LotNumber, &m.ExpiryDate, &m.Qty,
			&m.FromWarehouseCode, &m.FromWarehouseName, &m.FromLocation, &m.FromQCStatus,
			&m.ToWarehouseCode, &m.ToWarehouseName, &m.ToLocation, &m.ToQCStatus,
			&m.IsCrossWarehouse,
			&m.ContractorCode, &m.ContractorName, &m.ContractorNIP,
		)
	},
		sql.Named("include_staging", filter.IncludeStaging),
		sql.Named("from", fromArg),
		sql.Named("to", toArg),
	)
}

func (s Service) Items(ctx context.Context) ([]Item, error) {
	return query(ctx, s.Nexo, itemsSQL, func(r *sql.Rows, i *Item) error {
		return r.Scan(
			&i.ItemCode, &i.ItemName, &i.MaterialGroup, &i.ItemType, &i.Unit, &i.Buyer,
			&i.DefaultSupplier, &i.LeadTimeDays, &i.SupplierAvgLeadTimeDays,
			&i.SupplierPrice, &i.NetPrice, &i.GrossPrice, &i.WarehouseCode,
			&i.MinQty, &i.MaxQty, &i.Qty, &i.ReservedQty, &i.AvailableQty,
		)
	})
}

func (s Service) ItemUnits(ctx context.Context) ([]ItemUnit, error) {
	return query(ctx, s.Nexo, itemUnitsSQL, func(r *sql.Rows, u *ItemUnit) error {
		return r.Scan(
			&u.ItemCode, &u.ItemName, &u.Unit, &u.UnitName, &u.BaseUnit,
			&u.IsBase, &u.IsPurchaseDefault, &u.IsSalesDefault, &u.IsWarehouseDefault,
			&u.Precision, &u.Barcode, &u.UnitQty, &u.BaseQty, &u.ToBaseFactor, &u.ConversionSource,
		)
	})
}

func (s Service) Lots(ctx context.Context) ([]Lot, error) {
	return query(ctx, s.Nexo, lotsSQL, func(r *sql.Rows, l *Lot) error {
		return r.Scan(
			&l.LotID, &l.ItemCode, &l.ItemName, &l.MaterialGroup, &l.ItemType, &l.Unit,
			&l.WarehouseCode, &l.WarehouseName, &l.LotNumber,
			&l.ExpiryDate, &l.ReceiptDate, &l.QCStatus,
			&l.Qty, &l.ReservedQty, &l.AvailableQty,
			&l.ReceiptDocType, &l.ReceiptDocNo, &l.ReceiptQty, &l.ReceiptCurrency, &l.ReceiptFXRate,
			&l.UnitCost, &l.UnitCostPLN, &l.AdditionalCostPLN, &l.StockValuePLN, &l.CostCorrected, &l.CostDocNo,
		)
	})
}

func (s Service) PurchaseOrders(ctx context.Context) ([]PurchaseOrder, error) {
	return query(ctx, s.Nexo, purchaseSQL, func(r *sql.Rows, o *PurchaseOrder) error {
		return r.Scan(
			&o.OrderNo, &o.Status, &o.Flag, &o.DeliveryStatus, &o.Supplier, &o.SupplierNIP,
			&o.OrderDate, &o.OrderDueDate, &o.ExpectedDeliveryDate, &o.WarehouseCode,
			&o.LineNo, &o.ItemCode, &o.ItemName, &o.Unit, &o.Qty, &o.BaseQty,
			&o.ReceivedQty, &o.RemainingQty, &o.NetPrice, &o.NetAmount, &o.GrossAmount, &o.Currency, &o.Notes,
			&o.PZQty, &o.PZCount, &o.PZNumbers, &o.LastReceiptDate,
			&o.InvoicedQty, &o.InvoicedNetAmount, &o.InvoicedGrossAmount, &o.InvoicedCurrency,
			&o.InvoicedNetAmountPLN, &o.InvoicedGrossAmtPLN,
			&o.FZCount, &o.FZNumbers, &o.FZExternalNumbers,
			&o.KPZCount, &o.KPZNumbers, &o.KPZQtyDiff, &o.LastKPZDate,
			&o.KFZCount, &o.KFZNumbers, &o.KFZExternalNumbers, &o.LastKFZDate,
			&o.KFZQtyDiff, &o.KFZNetAmountDiff, &o.KFZGrossAmountDiff,
			&o.KFZNetAmountPLNDiff, &o.KFZGrossAmtPLNDiff,
		)
	})
}

func (s Service) PurchaseOrderRealizations(ctx context.Context) ([]PurchaseOrderRealization, error) {
	return query(ctx, s.Nexo, purchaseRealizationsSQL, func(r *sql.Rows, o *PurchaseOrderRealization) error {
		return r.Scan(
			&o.OrderNo, &o.OrderStatus, &o.OrderFlag, &o.OrderDate, &o.Supplier, &o.SupplierNIP,
			&o.OrderLineNo, &o.ItemCode, &o.ItemName, &o.Unit, &o.OrderQty, &o.OrderNetPrice, &o.OrderNetAmount, &o.OrderCurrency,
			&o.PZNo, &o.PZStatus, &o.PZDate, &o.PZWarehouseCode, &o.PZLineNo, &o.RealizedQty, &o.PZQty, &o.PZBaseQty,
			&o.FZNo, &o.FZExternalNo, &o.FZStatus, &o.FZDate, &o.FZLineNo,
			&o.FZQty, &o.FZBaseQty, &o.FZNetPrice, &o.FZNetAmount, &o.FZGrossAmount, &o.FZCurrency,
			&o.FZFXRate, &o.FZNetAmountPLN, &o.FZGrossAmountPLN,
			&o.KPZCount, &o.KPZNumbers, &o.LastKPZDate, &o.KPZQtyDiff, &o.EffectivePZQty,
			&o.KFZCount, &o.KFZNumbers, &o.KFZExternalNumbers, &o.LastKFZDate,
			&o.KFZQtyDiff, &o.KFZNetAmountDiff, &o.KFZGrossAmountDiff,
			&o.KFZNetAmountPLNDiff, &o.KFZGrossAmtPLNDiff,
			&o.EffectiveFZQty, &o.EffectiveFZNetAmount, &o.EffectiveFZGrossAmount,
			&o.EffectiveFZNetAmtPLN, &o.EffectiveFZGrossAmtPLN,
		)
	})
}

func (s Service) PurchaseOrderCorrections(ctx context.Context) ([]PurchaseOrderCorrection, error) {
	return query(ctx, s.Nexo, purchaseCorrectionsSQL, func(r *sql.Rows, c *PurchaseOrderCorrection) error {
		return r.Scan(
			&c.CorrectionType, &c.CorrectionNo, &c.CorrectionExternalNo, &c.CorrectionStatus, &c.CorrectionDate,
			&c.Supplier, &c.SupplierNIP, &c.WarehouseCode, &c.GeneratedFromTradeDoc,
			&c.CorrectedDocType, &c.CorrectedDocNo,
			&c.OrderNo, &c.OrderLineNo, &c.PZNo, &c.PZLineNo, &c.FZNo, &c.FZExternalNo, &c.FZLineNo,
			&c.LineNo, &c.ItemCode, &c.ItemName, &c.Unit, &c.Reason,
			&c.QtyBefore, &c.QtyAfter, &c.QtyDiff, &c.BaseQtyAfter, &c.BaseQtyDiff,
			&c.NetPriceBefore, &c.NetPriceAfter, &c.NetPriceDiff,
			&c.NetAmountBefore, &c.NetAmountAfter, &c.NetAmountDiff,
			&c.GrossAmountBefore, &c.GrossAmountAfter, &c.GrossAmountDiff,
			&c.Currency, &c.FXRate,
			&c.NetAmountAfterPLN, &c.NetAmountDiffPLN, &c.GrossAmountAfterPLN, &c.GrossAmountDiffPLN,
			&c.Notes,
		)
	})
}

func query[T any](ctx context.Context, pool *sql.DB, statement string, scan func(*sql.Rows, *T) error, args ...any) ([]T, error) {
	rows, err := pool.QueryContext(ctx, statement, args...)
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
