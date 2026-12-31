package nexowriter

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"
)

type RequestMeta struct {
	IdempotencyKey string
	CorrelationID  string
}

type ResponseMeta struct {
	StatusCode    int
	CorrelationID string
	RetryAfter    string
}

type CreateInterWarehouseReceiptRequest struct {
	SourceWarehouseSymbol      string                             `json:"source_warehouse_symbol"`
	DestinationWarehouseSymbol string                             `json:"destination_warehouse_symbol"`
	Items                      []InterWarehouseReceiptItemRequest `json:"items"`
	DocumentDate               *string                            `json:"document_date"`
	ExternalReference          *string                            `json:"external_reference"`
	Notes                      *string                            `json:"notes"`
	CategoryName               *string                            `json:"category_name"`
	Status                     *string                            `json:"status"`
	Subtitle                   *string                            `json:"subtitle"`
}

type InterWarehouseReceiptItemRequest struct {
	Symbol       *string                              `json:"symbol"`
	AsortymentID *int64                               `json:"asortyment_id"`
	Quantity     *decimal.Decimal                     `json:"quantity"`
	UnitSymbol   *string                              `json:"unit_symbol"`
	Description  *string                              `json:"description"`
	Batches      *[]InterWarehouseReceiptBatchRequest `json:"batches"`
}

type InterWarehouseReceiptBatchRequest struct {
	DeliveryCode   string           `json:"delivery_code"`
	Quantity       *decimal.Decimal `json:"quantity"`
	ExpirationDate *string          `json:"expiration_date"`
}

type InterWarehouseReceipt struct {
	NexoID                     int64               `json:"nexo_id"`
	DocumentNumber             string              `json:"document_number"`
	LinkedMMNexoID             *int64              `json:"linked_mm_nexo_id"`
	LinkedMMDocumentNumber     *string             `json:"linked_mm_document_number"`
	SourceWarehouseSymbol      string              `json:"source_warehouse_symbol"`
	DestinationWarehouseSymbol string              `json:"destination_warehouse_symbol"`
	Status                     string              `json:"status"`
	NetTotal                   decimal.NullDecimal `json:"net_total"`
	GrossTotal                 decimal.NullDecimal `json:"gross_total"`
	Currency                   *string             `json:"currency"`
	DocumentDate               *string             `json:"document_date"`
}

type InterWarehouseReceiptOperation struct {
	Status                 string  `json:"status"`
	NexoID                 *int64  `json:"nexo_id"`
	DocumentNumber         *string `json:"document_number"`
	LinkedMMNexoID         *int64  `json:"linked_mm_nexo_id"`
	LinkedMMDocumentNumber *string `json:"linked_mm_document_number"`
	Error                  any     `json:"error"`
	Errors                 []any   `json:"errors"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type UpstreamError struct {
	StatusCode    int
	Code          string
	Body          map[string]any
	RetryAfter    string
	CorrelationID string
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("nexo writer upstream error (%d): %s", e.StatusCode, e.Code)
}

func ValidateToken(v string) bool {
	if len(v) < 1 || len(v) > 128 || v == "." || v == ".." {
		return false
	}
	for i := 0; i < len(v); i++ {
		c := v[i]
		isLetter := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
		isDigit := c >= '0' && c <= '9'
		isAllowedPunct := c == '_' || c == '.' || c == ':' || c == '-'
		if !isLetter && !isDigit && !isAllowedPunct {
			return false
		}
	}
	return true
}

func (r CreateInterWarehouseReceiptRequest) Validate() []FieldError {
	var errs []FieldError

	if strings.TrimSpace(r.SourceWarehouseSymbol) == "" {
		errs = append(errs, FieldError{Field: "source_warehouse_symbol", Message: "is required"})
	}
	if strings.TrimSpace(r.DestinationWarehouseSymbol) == "" {
		errs = append(errs, FieldError{Field: "destination_warehouse_symbol", Message: "is required"})
	}

	if len(r.Items) < 1 || len(r.Items) > 500 {
		errs = append(errs, FieldError{Field: "items", Message: "must contain between 1 and 500 items"})
	}

	for i, item := range r.Items {
		prefix := fmt.Sprintf("items[%d]", i)

		hasSymbol := item.Symbol != nil && strings.TrimSpace(*item.Symbol) != ""
		if item.Symbol != nil && strings.TrimSpace(*item.Symbol) == "" {
			errs = append(errs, FieldError{Field: prefix + ".symbol", Message: "must not be empty"})
		}

		hasAsortymentID := item.AsortymentID != nil
		if hasAsortymentID && *item.AsortymentID <= 0 {
			errs = append(errs, FieldError{Field: prefix + ".asortyment_id", Message: "must be greater than 0"})
		}

		if (hasSymbol && hasAsortymentID) || (!hasSymbol && !hasAsortymentID && item.Symbol == nil) {
			errs = append(errs, FieldError{Field: prefix, Message: "must specify exactly one of symbol or asortyment_id"})
		}

		validItemQty := item.Quantity != nil && item.Quantity.GreaterThan(decimal.Zero)
		if !validItemQty {
			errs = append(errs, FieldError{Field: prefix + ".quantity", Message: "must be greater than 0"})
		}

		if item.Batches != nil {
			batches := *item.Batches
			if len(batches) == 0 {
				errs = append(errs, FieldError{Field: prefix + ".batches", Message: "must not be empty when provided"})
			} else {
				type batchKey struct {
					deliveryCode   string
					hasExpiration  bool
					expirationDate string
				}
				seen := make(map[batchKey]struct{}, len(batches))
				sum := decimal.Zero
				allBatchQtyValid := true

				for j, b := range batches {
					bPrefix := fmt.Sprintf("%s.batches[%d]", prefix, j)
					if strings.TrimSpace(b.DeliveryCode) == "" {
						errs = append(errs, FieldError{Field: bPrefix + ".delivery_code", Message: "is required"})
					}
					if b.Quantity == nil || !b.Quantity.GreaterThan(decimal.Zero) {
						errs = append(errs, FieldError{Field: bPrefix + ".quantity", Message: "must be greater than 0"})
						allBatchQtyValid = false
					} else {
						sum = sum.Add(*b.Quantity)
					}
					key := batchKey{deliveryCode: b.DeliveryCode}
					if b.ExpirationDate != nil {
						if !isValidDate(*b.ExpirationDate) {
							errs = append(errs, FieldError{Field: bPrefix + ".expiration_date", Message: "must be in YYYY-MM-DD format"})
						}
						key.hasExpiration = true
						key.expirationDate = *b.ExpirationDate
					}
					if _, exists := seen[key]; exists {
						errs = append(errs, FieldError{Field: bPrefix, Message: "duplicate (delivery_code, expiration_date) on item"})
					}
					seen[key] = struct{}{}
				}

				if validItemQty && allBatchQtyValid && !sum.Equal(*item.Quantity) {
					errs = append(errs, FieldError{Field: prefix + ".batches", Message: "sum of batch quantities must equal item quantity"})
				}
			}
		}
	}

	if r.DocumentDate != nil && !isValidDate(*r.DocumentDate) {
		errs = append(errs, FieldError{Field: "document_date", Message: "must be in YYYY-MM-DD format"})
	}
	if r.ExternalReference != nil && utf8.RuneCountInString(*r.ExternalReference) > 100 {
		errs = append(errs, FieldError{Field: "external_reference", Message: "must be at most 100 characters"})
	}
	if r.Notes != nil && utf8.RuneCountInString(*r.Notes) > 2000 {
		errs = append(errs, FieldError{Field: "notes", Message: "must be at most 2000 characters"})
	}
	if r.CategoryName != nil && utf8.RuneCountInString(*r.CategoryName) > 100 {
		errs = append(errs, FieldError{Field: "category_name", Message: "must be at most 100 characters"})
	}
	if r.Subtitle != nil && utf8.RuneCountInString(*r.Subtitle) > 200 {
		errs = append(errs, FieldError{Field: "subtitle", Message: "must be at most 200 characters"})
	}
	if r.Status != nil {
		switch *r.Status {
		case "received", "issued", "reserved", "partially_reserved", "deferred":
		default:
			errs = append(errs, FieldError{Field: "status", Message: "must be one of: received, issued, reserved, partially_reserved, deferred"})
		}
	}

	return errs
}

func isValidDate(s string) bool {
	if len(s) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}
