package mrp

import (
	"time"

	"github.com/shopspring/decimal"
)

type BOM struct {
	RecipeID        int64               `json:"recipe_id"`
	RecipeName      *string             `json:"recipe_name"`
	Revision        int                 `json:"revision"`
	IsLastRevision  bool                `json:"is_last_revision"`
	IsDefault       bool                `json:"is_default"`
	Status          string              `json:"status"`
	Approved        bool                `json:"approved"`
	Archived        bool                `json:"archived"`
	DeletedAtUTC    *time.Time          `json:"deleted_at_utc"`
	ItemCode        *string             `json:"item_code"`
	ItemName        *string             `json:"item_name"`
	BaseQty         decimal.NullDecimal `json:"base_qty"`
	BaseUnit        *string             `json:"base_unit"`
	BOMLineID       int64               `json:"bom_line_id"`
	OperationID     int64               `json:"operation_id"`
	OutputBOMLineID *int64              `json:"output_bom_line_id"`
	ComponentType   string              `json:"component_type"`
	ComponentCode   *string             `json:"component_code"`
	ComponentName   *string             `json:"component_name"`
	Qty             decimal.Decimal     `json:"qty"`
	Unit            *string             `json:"unit"`
	QtyType         string              `json:"qty_type"`
}

type ProductionOrder struct {
	SourceType       string              `json:"source_type"`
	OrderNo          string              `json:"order_no"`
	OrderPublicID    *string             `json:"order_public_id"`
	PlanNo           *string             `json:"plan_no"`
	OrderType        *string             `json:"order_type"`
	PlanPublicID     string              `json:"plan_public_id"`
	PositionID       int64               `json:"position_id"`
	Status           string              `json:"status"`
	PlannedStartDate *time.Time          `json:"planned_start_date"`
	PlannedEndDate   *time.Time          `json:"planned_end_date"`
	DeadlineDate     *time.Time          `json:"deadline_date"`
	ProductCode      *string             `json:"product_code"`
	ProductName      *string             `json:"product_name"`
	ProductQty       decimal.NullDecimal `json:"product_qty"`
	ProductUnit      *string             `json:"product_unit"`
	BatchNo          *string             `json:"batch_no"`
	ItemCode         string              `json:"item_code"`
	ItemName         string              `json:"item_name"`
	Unit             string              `json:"unit"`
	BOMType          string              `json:"bom_type"`
	Qty              decimal.Decimal     `json:"qty"`
	IssuedQty        decimal.Decimal     `json:"issued_qty"`
	RemainingQty     decimal.Decimal     `json:"remaining_qty"`
}

type ProductionOrderStatus struct {
	OrderID          int64               `json:"order_id"`
	OrderPublicID    string              `json:"order_public_id"`
	OrderNo          string              `json:"order_no"`
	PlanNo           *string             `json:"plan_no"`
	PlanPublicID     *string             `json:"plan_public_id"`
	OrderType        *string             `json:"order_type"`
	Status           string              `json:"status"`
	PlannedStartDate *time.Time          `json:"planned_start_date"`
	PlannedEndDate   *time.Time          `json:"planned_end_date"`
	DeadlineDate     *time.Time          `json:"deadline_date"`
	ActualStartDate  *time.Time          `json:"actual_start_date"`
	ActualEndDate    *time.Time          `json:"actual_end_date"`
	ProductCode      *string             `json:"product_code"`
	ProductName      *string             `json:"product_name"`
	ProductQty       decimal.NullDecimal `json:"product_qty"`
	ProductUnit      *string             `json:"product_unit"`
	BatchNo          *string             `json:"batch_no"`
	UpdatedAtUTC     time.Time           `json:"updated_at_utc"`
}

type ProductionOrderTraceability struct {
	OrderID            int64               `json:"order_id"`
	OrderPublicID      string              `json:"order_public_id"`
	OrderNo            string              `json:"order_no"`
	PlanNo             *string             `json:"plan_no"`
	OrderType          *string             `json:"order_type"`
	OrderStatus        string              `json:"order_status"`
	OrderStartDate     *time.Time          `json:"order_start_date"`
	OrderEndDate       *time.Time          `json:"order_end_date"`
	FinalProductCode   *string             `json:"final_product_code"`
	FinalProductName   *string             `json:"final_product_name"`
	FinalProductQty    decimal.NullDecimal `json:"final_product_qty"`
	FinalProductUnit   *string             `json:"final_product_unit"`
	FinalBatchID       *int64              `json:"final_batch_id"`
	FinalBatchNo       *string             `json:"final_batch_no"`
	OrderOperationID   int64               `json:"order_operation_id"`
	OperationSequence  string              `json:"operation_sequence"`
	OperationCode      string              `json:"operation_code"`
	OperationName      string              `json:"operation_name"`
	OperationStatus    string              `json:"operation_status"`
	OperationStartDate *time.Time          `json:"operation_start_date"`
	OperationEndDate   *time.Time          `json:"operation_end_date"`
	TransactionID      int64               `json:"transaction_id"`
	TransactionDateUTC time.Time           `json:"transaction_date_utc"`
	Direction          string              `json:"direction"`
	MovementType       string              `json:"movement_type"`
	IsFinalProduct     bool                `json:"is_final_product"`
	BOMID              *int64              `json:"bom_id"`
	OutputBOMID        *int64              `json:"output_bom_id"`
	PlannedQty         decimal.NullDecimal `json:"planned_qty"`
	ItemCode           string              `json:"item_code"`
	ItemName           string              `json:"item_name"`
	MaterialGroup      *string             `json:"material_group"`
	ItemType           *string             `json:"item_type"`
	Unit               string              `json:"unit"`
	BatchID            *int64              `json:"batch_id"`
	LotNumber          *string             `json:"lot_number"`
	ExpiryDate         *time.Time          `json:"expiry_date"`
	Qty                decimal.Decimal     `json:"qty"`
	WarehouseCode      *string             `json:"warehouse_code"`
	WarehouseName      *string             `json:"warehouse_name"`
	SettlementSequence *int64              `json:"settlement_sequence"`
	IsSettled          bool                `json:"is_settled"`
	WithoutDocument    bool                `json:"without_document"`
	WMSDocNo           *string             `json:"wms_doc_no"`
	ERPDocNo           *string             `json:"erp_doc_no"`
	OutputItemCode     *string             `json:"output_item_code"`
	OutputItemName     *string             `json:"output_item_name"`
	OutputBatchID      *int64              `json:"output_batch_id"`
	OutputLotNumber    *string             `json:"output_lot_number"`
	OutputExpiryDate   *time.Time          `json:"output_expiry_date"`
}

type Supplier struct {
	SupplierID         int64               `json:"supplier_id"`
	ShortName          string              `json:"short_name"`
	Name               *string             `json:"name"`
	NIP                *string             `json:"nip"`
	NIPEU              *string             `json:"nip_eu"`
	EUTaxpayer         bool                `json:"eu_taxpayer"`
	REGON              *string             `json:"regon"`
	KRS                *string             `json:"krs"`
	Active             bool                `json:"active"`
	Notes              *string             `json:"notes"`
	Email              *string             `json:"email"`
	Emails             *string             `json:"emails"`
	Phone              *string             `json:"phone"`
	Phones             *string             `json:"phones"`
	Website            *string             `json:"website"`
	Street             *string             `json:"street"`
	PostalCode         *string             `json:"postal_code"`
	City               *string             `json:"city"`
	Country            *string             `json:"country"`
	CountryCode        *string             `json:"country_code"`
	AddressFull        *string             `json:"address_full"`
	Groups             *string             `json:"groups"`
	Tags               *string             `json:"tags"`
	Flag               *string             `json:"flag"`
	DeliveryQuality    *string             `json:"delivery_quality"`
	AvgLeadTimeDays    decimal.NullDecimal `json:"avg_lead_time_days"`
	SuppliedItemsCount int64               `json:"supplied_items_count"`
	PaymentTermsDays   *int64              `json:"payment_terms_days"`
}

type Lot struct {
	LotID             int64               `json:"lot_id"`
	ItemCode          string              `json:"item_code"`
	ItemName          string              `json:"item_name"`
	MaterialGroup     *string             `json:"material_group"`
	ItemType          string              `json:"item_type"`
	Unit              *string             `json:"unit"`
	WarehouseCode     string              `json:"warehouse_code"`
	WarehouseName     string              `json:"warehouse_name"`
	LotNumber         *string             `json:"lot_number"`
	ExpiryDate        *time.Time          `json:"expiry_date"`
	ReceiptDate       *time.Time          `json:"receipt_date"`
	QCStatus          string              `json:"qc_status"`
	Qty               decimal.Decimal     `json:"qty"`
	ReservedQty       decimal.Decimal     `json:"reserved_qty"`
	AvailableQty      decimal.Decimal     `json:"available_qty"`
	ReceiptDocType    *string             `json:"receipt_doc_type"`
	ReceiptDocNo      *string             `json:"receipt_doc_no"`
	ReceiptQty        decimal.NullDecimal `json:"receipt_qty"`
	ReceiptCurrency   *string             `json:"receipt_currency"`
	ReceiptFXRate     decimal.NullDecimal `json:"receipt_fx_rate"`
	UnitCost          decimal.NullDecimal `json:"unit_cost"`
	UnitCostPLN       decimal.NullDecimal `json:"unit_cost_pln"`
	AdditionalCostPLN decimal.Decimal     `json:"additional_cost_pln"`
	StockValuePLN     decimal.NullDecimal `json:"stock_value_pln"`
	CostCorrected     bool                `json:"cost_corrected"`
	CostDocNo         *string             `json:"cost_doc_no"`
}

type Stock struct {
	ItemCode string              `json:"item_code"`
	Qty      decimal.Decimal     `json:"qty"`
	MinQty   decimal.NullDecimal `json:"min_qty"`
	MaxQty   decimal.NullDecimal `json:"max_qty"`
}

type WMSLot struct {
	BatchID       int64           `json:"batch_id"`
	ItemCode      string          `json:"item_code"`
	ItemName      string          `json:"item_name"`
	MaterialGroup *string         `json:"material_group"`
	ItemType      *string         `json:"item_type"`
	Unit          *string         `json:"unit"`
	WarehouseCode string          `json:"warehouse_code"`
	WarehouseName string          `json:"warehouse_name"`
	LotNumber     *string         `json:"lot_number"`
	ExpiryDate    *time.Time      `json:"expiry_date"`
	QCStatus      string          `json:"qc_status"`
	Qty           decimal.Decimal `json:"qty"`
	ReservedQty   decimal.Decimal `json:"reserved_qty"`
	AvailableQty  decimal.Decimal `json:"available_qty"`
	LocationCount int64           `json:"location_count"`
	Locations     *string         `json:"locations"`
	HasBlockedLoc bool            `json:"has_blocked_location"`
}

type WMSMovementsFilter struct {
	From           *time.Time
	ToExclusive    *time.Time
	IncludeStaging bool
}

type WMSMovement struct {
	MovementID        int64           `json:"movement_id"`
	MovementDateUTC   time.Time       `json:"movement_date_utc"`
	Direction         string          `json:"direction"`
	MovementType      string          `json:"movement_type"`
	WMSModule         string          `json:"wms_module"`
	DocumentID        int64           `json:"document_id"`
	WMSDocNo          string          `json:"wms_doc_no"`
	BaseDocNo         *string         `json:"base_doc_no"`
	ReferenceNo       *string         `json:"reference_no"`
	ERPDocNo          *string         `json:"erp_doc_no"`
	ProductionOrderNo *string         `json:"production_order_no"`
	ItemCode          string          `json:"item_code"`
	ItemName          string          `json:"item_name"`
	MaterialGroup     *string         `json:"material_group"`
	ItemType          *string         `json:"item_type"`
	Unit              string          `json:"unit"`
	BatchID           int64           `json:"batch_id"`
	LotNumber         *string         `json:"lot_number"`
	ExpiryDate        *time.Time      `json:"expiry_date"`
	Qty               decimal.Decimal `json:"qty"`
	FromWarehouseCode *string         `json:"from_warehouse_code"`
	FromWarehouseName *string         `json:"from_warehouse_name"`
	FromLocation      *string         `json:"from_location"`
	FromQCStatus      *string         `json:"from_qc_status"`
	ToWarehouseCode   *string         `json:"to_warehouse_code"`
	ToWarehouseName   *string         `json:"to_warehouse_name"`
	ToLocation        *string         `json:"to_location"`
	ToQCStatus        *string         `json:"to_qc_status"`
	IsCrossWarehouse  bool            `json:"is_cross_warehouse"`
	ContractorCode    *string         `json:"contractor_code"`
	ContractorName    *string         `json:"contractor_name"`
	ContractorNIP     *string         `json:"contractor_nip"`
}

type Item struct {
	ItemCode                string              `json:"item_code"`
	ItemName                string              `json:"item_name"`
	MaterialGroup           *string             `json:"material_group"`
	ItemType                string              `json:"item_type"`
	Unit                    *string             `json:"unit"`
	Buyer                   *string             `json:"buyer"`
	DefaultSupplier         *string             `json:"default_supplier"`
	LeadTimeDays            *int64              `json:"lead_time_days"`
	SupplierAvgLeadTimeDays decimal.NullDecimal `json:"supplier_avg_lead_time_days"`
	SupplierPrice           decimal.NullDecimal `json:"supplier_price"`
	NetPrice                decimal.NullDecimal `json:"net_price"`
	GrossPrice              decimal.NullDecimal `json:"gross_price"`
	WarehouseCode           *string             `json:"warehouse_code"`
	MinQty                  decimal.NullDecimal `json:"min_qty"`
	MaxQty                  decimal.NullDecimal `json:"max_qty"`
	Qty                     decimal.NullDecimal `json:"qty"`
	ReservedQty             decimal.NullDecimal `json:"reserved_qty"`
	AvailableQty            decimal.NullDecimal `json:"available_qty"`
}

type ItemUnit struct {
	ItemCode           string              `json:"item_code"`
	ItemName           string              `json:"item_name"`
	Unit               string              `json:"unit"`
	UnitName           *string             `json:"unit_name"`
	BaseUnit           *string             `json:"base_unit"`
	IsBase             bool                `json:"is_base"`
	IsPurchaseDefault  bool                `json:"is_purchase_default"`
	IsSalesDefault     bool                `json:"is_sales_default"`
	IsWarehouseDefault bool                `json:"is_warehouse_default"`
	Precision          *int64              `json:"precision"`
	Barcode            *string             `json:"barcode"`
	UnitQty            decimal.NullDecimal `json:"unit_qty"`
	BaseQty            decimal.NullDecimal `json:"base_qty"`
	ToBaseFactor       decimal.NullDecimal `json:"to_base_factor"`
	ConversionSource   string              `json:"conversion_source"`
}

type PurchaseOrder struct {
	OrderNo              string              `json:"order_no"`
	Status               *string             `json:"status"`
	Flag                 *string             `json:"flag"`
	DeliveryStatus       string              `json:"delivery_status"`
	Supplier             *string             `json:"supplier"`
	SupplierNIP          *string             `json:"supplier_nip"`
	OrderDate            *time.Time          `json:"order_date"`
	OrderDueDate         *time.Time          `json:"order_due_date"`
	ExpectedDeliveryDate *time.Time          `json:"expected_delivery_date"`
	WarehouseCode        *string             `json:"warehouse_code"`
	LineNo               int64               `json:"line_no"`
	ItemCode             string              `json:"item_code"`
	ItemName             string              `json:"item_name"`
	Unit                 *string             `json:"unit"`
	Qty                  decimal.Decimal     `json:"qty"`
	BaseQty              decimal.NullDecimal `json:"base_qty"`
	ReceivedQty          decimal.Decimal     `json:"received_qty"`
	RemainingQty         decimal.Decimal     `json:"remaining_qty"`
	NetPrice             decimal.NullDecimal `json:"net_price"`
	NetAmount            decimal.NullDecimal `json:"net_amount"`
	GrossAmount          decimal.NullDecimal `json:"gross_amount"`
	Currency             *string             `json:"currency"`
	Notes                *string             `json:"notes"`
	PZQty                decimal.Decimal     `json:"pz_qty"`
	PZCount              int64               `json:"pz_count"`
	PZNumbers            *string             `json:"pz_numbers"`
	LastReceiptDate      *time.Time          `json:"last_receipt_date"`
	InvoicedQty          decimal.Decimal     `json:"invoiced_qty"`
	InvoicedNetAmount    decimal.NullDecimal `json:"invoiced_net_amount"`
	InvoicedGrossAmount  decimal.NullDecimal `json:"invoiced_gross_amount"`
	InvoicedCurrency     *string             `json:"invoiced_currency"`
	InvoicedNetAmountPLN decimal.NullDecimal `json:"invoiced_net_amount_pln"`
	InvoicedGrossAmtPLN  decimal.NullDecimal `json:"invoiced_gross_amount_pln"`
	FZCount              int64               `json:"fz_count"`
	FZNumbers            *string             `json:"fz_numbers"`
	FZExternalNumbers    *string             `json:"fz_external_numbers"`
	KPZCount             int64               `json:"kpz_count"`
	KPZNumbers           *string             `json:"kpz_numbers"`
	KPZQtyDiff           decimal.Decimal     `json:"kpz_qty_diff"`
	LastKPZDate          *time.Time          `json:"last_kpz_date"`
	KFZCount             int64               `json:"kfz_count"`
	KFZNumbers           *string             `json:"kfz_numbers"`
	KFZExternalNumbers   *string             `json:"kfz_external_numbers"`
	LastKFZDate          *time.Time          `json:"last_kfz_date"`
	KFZQtyDiff           decimal.Decimal     `json:"kfz_qty_diff"`
	KFZNetAmountDiff     decimal.NullDecimal `json:"kfz_net_amount_diff"`
	KFZGrossAmountDiff   decimal.NullDecimal `json:"kfz_gross_amount_diff"`
	KFZNetAmountPLNDiff  decimal.NullDecimal `json:"kfz_net_amount_pln_diff"`
	KFZGrossAmtPLNDiff   decimal.NullDecimal `json:"kfz_gross_amount_pln_diff"`
}

type PurchaseOrderRealization struct {
	OrderNo                string              `json:"order_no"`
	OrderStatus            *string             `json:"order_status"`
	OrderFlag              *string             `json:"order_flag"`
	OrderDate              *time.Time          `json:"order_date"`
	Supplier               *string             `json:"supplier"`
	SupplierNIP            *string             `json:"supplier_nip"`
	OrderLineNo            int64               `json:"order_line_no"`
	ItemCode               string              `json:"item_code"`
	ItemName               string              `json:"item_name"`
	Unit                   *string             `json:"unit"`
	OrderQty               decimal.Decimal     `json:"order_qty"`
	OrderNetPrice          decimal.NullDecimal `json:"order_net_price"`
	OrderNetAmount         decimal.NullDecimal `json:"order_net_amount"`
	OrderCurrency          *string             `json:"order_currency"`
	PZNo                   string              `json:"pz_no"`
	PZStatus               *string             `json:"pz_status"`
	PZDate                 *time.Time          `json:"pz_date"`
	PZWarehouseCode        *string             `json:"pz_warehouse_code"`
	PZLineNo               int64               `json:"pz_line_no"`
	RealizedQty            decimal.Decimal     `json:"realized_qty"`
	PZQty                  decimal.Decimal     `json:"pz_qty"`
	PZBaseQty              decimal.NullDecimal `json:"pz_base_qty"`
	FZNo                   *string             `json:"fz_no"`
	FZExternalNo           *string             `json:"fz_external_no"`
	FZStatus               *string             `json:"fz_status"`
	FZDate                 *time.Time          `json:"fz_date"`
	FZLineNo               *int64              `json:"fz_line_no"`
	FZQty                  decimal.NullDecimal `json:"fz_qty"`
	FZBaseQty              decimal.NullDecimal `json:"fz_base_qty"`
	FZNetPrice             decimal.NullDecimal `json:"fz_net_price"`
	FZNetAmount            decimal.NullDecimal `json:"fz_net_amount"`
	FZGrossAmount          decimal.NullDecimal `json:"fz_gross_amount"`
	FZCurrency             *string             `json:"fz_currency"`
	FZFXRate               decimal.NullDecimal `json:"fz_fx_rate"`
	FZNetAmountPLN         decimal.NullDecimal `json:"fz_net_amount_pln"`
	FZGrossAmountPLN       decimal.NullDecimal `json:"fz_gross_amount_pln"`
	KPZCount               int64               `json:"kpz_count"`
	KPZNumbers             *string             `json:"kpz_numbers"`
	LastKPZDate            *time.Time          `json:"last_kpz_date"`
	KPZQtyDiff             decimal.Decimal     `json:"kpz_qty_diff"`
	EffectivePZQty         decimal.Decimal     `json:"effective_pz_qty"`
	KFZCount               int64               `json:"kfz_count"`
	KFZNumbers             *string             `json:"kfz_numbers"`
	KFZExternalNumbers     *string             `json:"kfz_external_numbers"`
	LastKFZDate            *time.Time          `json:"last_kfz_date"`
	KFZQtyDiff             decimal.Decimal     `json:"kfz_qty_diff"`
	KFZNetAmountDiff       decimal.NullDecimal `json:"kfz_net_amount_diff"`
	KFZGrossAmountDiff     decimal.NullDecimal `json:"kfz_gross_amount_diff"`
	KFZNetAmountPLNDiff    decimal.NullDecimal `json:"kfz_net_amount_pln_diff"`
	KFZGrossAmtPLNDiff     decimal.NullDecimal `json:"kfz_gross_amount_pln_diff"`
	EffectiveFZQty         decimal.NullDecimal `json:"effective_fz_qty"`
	EffectiveFZNetAmount   decimal.NullDecimal `json:"effective_fz_net_amount"`
	EffectiveFZGrossAmount decimal.NullDecimal `json:"effective_fz_gross_amount"`
	EffectiveFZNetAmtPLN   decimal.NullDecimal `json:"effective_fz_net_amount_pln"`
	EffectiveFZGrossAmtPLN decimal.NullDecimal `json:"effective_fz_gross_amount_pln"`
}

type PurchaseOrderCorrection struct {
	CorrectionType        string              `json:"correction_type"`
	CorrectionNo          string              `json:"correction_no"`
	CorrectionExternalNo  *string             `json:"correction_external_no"`
	CorrectionStatus      *string             `json:"correction_status"`
	CorrectionDate        *time.Time          `json:"correction_date"`
	Supplier              *string             `json:"supplier"`
	SupplierNIP           *string             `json:"supplier_nip"`
	WarehouseCode         *string             `json:"warehouse_code"`
	GeneratedFromTradeDoc bool                `json:"generated_from_trade_doc"`
	CorrectedDocType      *string             `json:"corrected_doc_type"`
	CorrectedDocNo        *string             `json:"corrected_doc_no"`
	OrderNo               *string             `json:"order_no"`
	OrderLineNo           *int64              `json:"order_line_no"`
	PZNo                  *string             `json:"pz_no"`
	PZLineNo              *int64              `json:"pz_line_no"`
	FZNo                  *string             `json:"fz_no"`
	FZExternalNo          *string             `json:"fz_external_no"`
	FZLineNo              *int64              `json:"fz_line_no"`
	LineNo                int64               `json:"line_no"`
	ItemCode              *string             `json:"item_code"`
	ItemName              *string             `json:"item_name"`
	Unit                  *string             `json:"unit"`
	Reason                *string             `json:"reason"`
	QtyBefore             decimal.NullDecimal `json:"qty_before"`
	QtyAfter              decimal.Decimal     `json:"qty_after"`
	QtyDiff               decimal.NullDecimal `json:"qty_diff"`
	BaseQtyAfter          decimal.NullDecimal `json:"base_qty_after"`
	BaseQtyDiff           decimal.NullDecimal `json:"base_qty_diff"`
	NetPriceBefore        decimal.NullDecimal `json:"net_price_before"`
	NetPriceAfter         decimal.NullDecimal `json:"net_price_after"`
	NetPriceDiff          decimal.NullDecimal `json:"net_price_diff"`
	NetAmountBefore       decimal.NullDecimal `json:"net_amount_before"`
	NetAmountAfter        decimal.NullDecimal `json:"net_amount_after"`
	NetAmountDiff         decimal.NullDecimal `json:"net_amount_diff"`
	GrossAmountBefore     decimal.NullDecimal `json:"gross_amount_before"`
	GrossAmountAfter      decimal.NullDecimal `json:"gross_amount_after"`
	GrossAmountDiff       decimal.NullDecimal `json:"gross_amount_diff"`
	Currency              *string             `json:"currency"`
	FXRate                decimal.NullDecimal `json:"fx_rate"`
	NetAmountAfterPLN     decimal.NullDecimal `json:"net_amount_after_pln"`
	NetAmountDiffPLN      decimal.NullDecimal `json:"net_amount_diff_pln"`
	GrossAmountAfterPLN   decimal.NullDecimal `json:"gross_amount_after_pln"`
	GrossAmountDiffPLN    decimal.NullDecimal `json:"gross_amount_diff_pln"`
	Notes                 *string             `json:"notes"`
}
