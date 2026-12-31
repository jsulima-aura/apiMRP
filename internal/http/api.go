package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"mrp-erp-api/internal/mrp"
	"mrp-erp-api/internal/nexowriter"
)

type Repository interface {
	BOM(context.Context) ([]mrp.BOM, error)
	ProductionOrders(context.Context) ([]mrp.ProductionOrder, error)
	ProductionOrderStatuses(context.Context) ([]mrp.ProductionOrderStatus, error)
	ProductionOrderTraceability(context.Context) ([]mrp.ProductionOrderTraceability, error)
	Suppliers(context.Context) ([]mrp.Supplier, error)
	Stock(context.Context) ([]mrp.Stock, error)
	WMSLots(context.Context) ([]mrp.WMSLot, error)
	WMSMovements(context.Context, mrp.WMSMovementsFilter) ([]mrp.WMSMovement, error)
	Items(context.Context) ([]mrp.Item, error)
	ItemUnits(context.Context) ([]mrp.ItemUnit, error)
	Lots(context.Context) ([]mrp.Lot, error)
	PurchaseOrders(context.Context) ([]mrp.PurchaseOrder, error)
	PurchaseOrderRealizations(context.Context) ([]mrp.PurchaseOrderRealization, error)
	PurchaseOrderCorrections(context.Context) ([]mrp.PurchaseOrderCorrection, error)
}

type NexoWriter interface {
	Timeout() time.Duration
	CreateInterWarehouseReceipt(context.Context, nexowriter.CreateInterWarehouseReceiptRequest, nexowriter.RequestMeta) (nexowriter.InterWarehouseReceipt, nexowriter.ResponseMeta, error)
	GetInterWarehouseReceiptOperation(context.Context, string, nexowriter.RequestMeta) (nexowriter.InterWarehouseReceiptOperation, nexowriter.ResponseMeta, error)
}

type Option func(*options)

type options struct {
	nexoWriter NexoWriter
}

func WithNexoWriter(w NexoWriter) Option {
	return func(o *options) {
		o.nexoWriter = w
	}
}

func New(repo Repository, token string, timeout time.Duration, opts ...Option) http.Handler {
	var o options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}

	api := http.NewServeMux()
	api.HandleFunc("GET /api/v1/bom", bomHandler(repo, timeout))
	api.HandleFunc("GET /api/v1/production-orders", fetch("wms", timeout, repo.ProductionOrders))
	api.HandleFunc("GET /api/v1/production-orders/statuses", fetch("wms", timeout, repo.ProductionOrderStatuses))
	api.HandleFunc("GET /api/v1/production-orders/traceability", fetch("wms", timeout, repo.ProductionOrderTraceability))
	api.HandleFunc("GET /api/v1/nexo/suppliers", fetch("nexo", timeout, repo.Suppliers))
	api.HandleFunc("GET /api/v1/wms/stock", fetch("wms", timeout, repo.Stock))
	api.HandleFunc("GET /api/v1/wms/lots", fetch("wms", timeout, repo.WMSLots))
	api.HandleFunc("GET /api/v1/wms/movements", wmsMovementsHandler(repo, timeout))
	api.HandleFunc("GET /api/v1/nexo/items", fetch("nexo", timeout, repo.Items))
	api.HandleFunc("GET /api/v1/nexo/items/units", fetch("nexo", timeout, repo.ItemUnits))
	api.HandleFunc("GET /api/v1/nexo/lots", fetch("nexo", timeout, repo.Lots))
	api.HandleFunc("GET /api/v1/nexo/purchase-orders", fetch("nexo", timeout, repo.PurchaseOrders))
	api.HandleFunc("GET /api/v1/nexo/purchase-orders/realizations", fetch("nexo", timeout, repo.PurchaseOrderRealizations))
	api.HandleFunc("GET /api/v1/nexo/purchase-orders/corrections", fetch("nexo", timeout, repo.PurchaseOrderCorrections))
	api.HandleFunc("POST /api/v1/nexo/inter-warehouse-receipts", createInterWarehouseReceiptHandler(o.nexoWriter))
	api.HandleFunc("/api/v1/nexo/inter-warehouse-receipts", methodNotAllowed("POST"))
	api.HandleFunc("GET /api/v1/nexo/inter-warehouse-receipts/operations/{idempotencyKey}", getInterWarehouseReceiptOperationHandler(o.nexoWriter))
	api.HandleFunc("/api/v1/nexo/inter-warehouse-receipts/operations/{idempotencyKey}", methodNotAllowed("GET, HEAD"))
	api.HandleFunc("/api/v1/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeError(w, 405, "method_not_allowed")
			return
		}
		writeError(w, 404, "not_found")
	})
	mux := http.NewServeMux()
	mux.Handle("/api/v1/", authorize(token, api))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})
	return logging(mux)
}

func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed")
	}
}

func bomHandler(repo Repository, timeout time.Duration) http.HandlerFunc {
	all := fetch("wms", timeout, repo.BOM)
	defaults := fetch("wms", timeout, func(ctx context.Context) ([]mrp.BOM, error) {
		rows, err := repo.BOM(ctx)
		if err != nil {
			return nil, err
		}
		var filtered []mrp.BOM
		for _, row := range rows {
			if row.IsDefault {
				filtered = append(filtered, row)
			}
		}
		return filtered, nil
	})
	return func(w http.ResponseWriter, r *http.Request) {
		values, present := r.URL.Query()["default"]
		switch {
		case !present || len(values) == 1 && values[0] == "false":
			all(w, r)
		case len(values) == 1 && values[0] == "true":
			defaults(w, r)
		default:
			writeError(w, http.StatusBadRequest, "invalid_parameter")
		}
	}
}

func wmsMovementsHandler(repo Repository, timeout time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var filter mrp.WMSMovementsFilter

		if values, present := q["include_staging"]; present {
			switch {
			case len(values) == 1 && values[0] == "false":
			case len(values) == 1 && values[0] == "true":
				filter.IncludeStaging = true
			default:
				writeError(w, http.StatusBadRequest, "invalid_parameter")
				return
			}
		}

		var fromDate, toDate *time.Time
		if values, present := q["from"]; present {
			if len(values) != 1 {
				writeError(w, http.StatusBadRequest, "invalid_parameter")
				return
			}
			parsed, err := time.Parse("2006-01-02", values[0])
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid_parameter")
				return
			}
			t := parsed.UTC()
			fromDate = &t
			filter.From = &t
		}

		if values, present := q["to"]; present {
			if len(values) != 1 {
				writeError(w, http.StatusBadRequest, "invalid_parameter")
				return
			}
			parsed, err := time.Parse("2006-01-02", values[0])
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid_parameter")
				return
			}
			t := parsed.UTC()
			toDate = &t
			excl := t.AddDate(0, 0, 1)
			filter.ToExclusive = &excl
		}

		if fromDate != nil && toDate != nil && toDate.Before(*fromDate) {
			writeError(w, http.StatusBadRequest, "invalid_parameter")
			return
		}

		fetch("wms", timeout, func(ctx context.Context) ([]mrp.WMSMovement, error) {
			return repo.WMSMovements(ctx, filter)
		})(w, r)
	}
}

type envelope[T any] struct {
	Source    string    `json:"source"`
	FetchedAt time.Time `json:"fetched_at"`
	Count     int       `json:"count"`
	Data      []T       `json:"data"`
}

func fetch[T any](source string, timeout time.Duration, load func(context.Context) ([]T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		data, err := load(ctx)
		var netErr net.Error
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
			writeError(w, 504, "query_timeout")
		case err != nil:
			writeError(w, 502, "database_error")
		default:
			if data == nil {
				data = []T{}
			}
			writeJSON(w, 200, envelope[T]{source, time.Now().UTC(), len(data), data})
		}
	}
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	payload, err := json.Marshal(body)
	if err != nil {
		slog.Error("response encoding failed")
		status, payload = 500, []byte(`{"error":"internal_error"}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(payload); err != nil {
		slog.Warn("response write failed")
	}
}
