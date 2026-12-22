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
	LotID         int64           `json:"lot_id"`
	ItemCode      string          `json:"item_code"`
	ItemName      string          `json:"item_name"`
	MaterialGroup *string         `json:"material_group"`
	ItemType      string          `json:"item_type"`
	Unit          *string         `json:"unit"`
	WarehouseCode string          `json:"warehouse_code"`
	WarehouseName string          `json:"warehouse_name"`
	LotNumber     *string         `json:"lot_number"`
	ExpiryDate    *time.Time      `json:"expiry_date"`
	ReceiptDate   *time.Time      `json:"receipt_date"`
	QCStatus      string          `json:"qc_status"`
	Qty           decimal.Decimal `json:"qty"`
	ReservedQty   decimal.Decimal `json:"reserved_qty"`
	AvailableQty  decimal.Decimal `json:"available_qty"`
}

type Stock struct {
	ItemCode string              `json:"item_code"`
	Qty      decimal.Decimal     `json:"qty"`
	MinQty   decimal.NullDecimal `json:"min_qty"`
	MaxQty   decimal.NullDecimal `json:"max_qty"`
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
}

type PurchaseOrderRealization struct {
	OrderNo          string              `json:"order_no"`
	OrderStatus      *string             `json:"order_status"`
	OrderFlag        *string             `json:"order_flag"`
	OrderDate        *time.Time          `json:"order_date"`
	Supplier         *string             `json:"supplier"`
	SupplierNIP      *string             `json:"supplier_nip"`
	OrderLineNo      int64               `json:"order_line_no"`
	ItemCode         string              `json:"item_code"`
	ItemName         string              `json:"item_name"`
	Unit             *string             `json:"unit"`
	OrderQty         decimal.Decimal     `json:"order_qty"`
	OrderNetPrice    decimal.NullDecimal `json:"order_net_price"`
	OrderNetAmount   decimal.NullDecimal `json:"order_net_amount"`
	OrderCurrency    *string             `json:"order_currency"`
	PZNo             string              `json:"pz_no"`
	PZStatus         *string             `json:"pz_status"`
	PZDate           *time.Time          `json:"pz_date"`
	PZWarehouseCode  *string             `json:"pz_warehouse_code"`
	PZLineNo         int64               `json:"pz_line_no"`
	RealizedQty      decimal.Decimal     `json:"realized_qty"`
	PZQty            decimal.Decimal     `json:"pz_qty"`
	PZBaseQty        decimal.NullDecimal `json:"pz_base_qty"`
	FZNo             *string             `json:"fz_no"`
	FZExternalNo     *string             `json:"fz_external_no"`
	FZStatus         *string             `json:"fz_status"`
	FZDate           *time.Time          `json:"fz_date"`
	FZLineNo         *int64              `json:"fz_line_no"`
	FZQty            decimal.NullDecimal `json:"fz_qty"`
	FZBaseQty        decimal.NullDecimal `json:"fz_base_qty"`
	FZNetPrice       decimal.NullDecimal `json:"fz_net_price"`
	FZNetAmount      decimal.NullDecimal `json:"fz_net_amount"`
	FZGrossAmount    decimal.NullDecimal `json:"fz_gross_amount"`
	FZCurrency       *string             `json:"fz_currency"`
	FZFXRate         decimal.NullDecimal `json:"fz_fx_rate"`
	FZNetAmountPLN   decimal.NullDecimal `json:"fz_net_amount_pln"`
	FZGrossAmountPLN decimal.NullDecimal `json:"fz_gross_amount_pln"`
}
