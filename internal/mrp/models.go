package mrp

import (
	"time"

	"github.com/shopspring/decimal"
)

type BOM struct {
	ItemCode      string          `json:"item_code"`
	ComponentCode string          `json:"component_code"`
	Qty           decimal.Decimal `json:"qty"`
	Approved      bool            `json:"approved"`
}

type ProductionOrder struct {
	OrderNo  string          `json:"order_no"`
	ItemCode string          `json:"item_code"`
	Qty      decimal.Decimal `json:"qty"`
}

type Stock struct {
	ItemCode string              `json:"item_code"`
	Qty      decimal.Decimal     `json:"qty"`
	MinQty   decimal.NullDecimal `json:"min_qty"`
	MaxQty   decimal.NullDecimal `json:"max_qty"`
}

type PurchaseOrder struct {
	OrderNo              string          `json:"order_no"`
	ItemCode             string          `json:"item_code"`
	Supplier             string          `json:"supplier"`
	Qty                  decimal.Decimal `json:"qty"`
	OrderDate            time.Time       `json:"order_date"`
	ExpectedDeliveryDate *time.Time      `json:"expected_delivery_date"`
}
