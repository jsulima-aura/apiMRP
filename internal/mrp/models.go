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
	PlanPublicID     *string             `json:"plan_public_id"`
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

type Lot struct {
	LotID         int64           `json:"lot_id"`
	ItemCode      string          `json:"item_code"`
	ItemName      string          `json:"item_name"`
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
	Supplier             *string             `json:"supplier"`
	SupplierNIP          *string             `json:"supplier_nip"`
	OrderDate            *time.Time          `json:"order_date"`
	OrderDueDate         *time.Time          `json:"order_due_date"`
	ExpectedDeliveryDate *time.Time          `json:"expected_delivery_date"`
	WarehouseCode        *string             `json:"warehouse_code"`
	LineNo               int64               `json:"line_no"`
	ItemCode             string              `json:"item_code"`
	ItemName             string              `json:"item_name"`
	Qty                  decimal.Decimal     `json:"qty"`
	BaseQty              decimal.NullDecimal `json:"base_qty"`
	ReceivedQty          decimal.Decimal     `json:"received_qty"`
	RemainingQty         decimal.Decimal     `json:"remaining_qty"`
	NetPrice             decimal.NullDecimal `json:"net_price"`
	Notes                *string             `json:"notes"`
}
