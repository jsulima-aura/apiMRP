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
)

type Repository interface {
	BOM(context.Context) ([]mrp.BOM, error)
	ProductionOrders(context.Context) ([]mrp.ProductionOrder, error)
	ProductionOrderStatuses(context.Context) ([]mrp.ProductionOrderStatus, error)
	ProductionOrderTraceability(context.Context) ([]mrp.ProductionOrderTraceability, error)
	Suppliers(context.Context) ([]mrp.Supplier, error)
	Stock(context.Context) ([]mrp.Stock, error)
	WMSLots(context.Context) ([]mrp.WMSLot, error)
	Items(context.Context) ([]mrp.Item, error)
	ItemUnits(context.Context) ([]mrp.ItemUnit, error)
	Lots(context.Context) ([]mrp.Lot, error)
	PurchaseOrders(context.Context) ([]mrp.PurchaseOrder, error)
	PurchaseOrderRealizations(context.Context) ([]mrp.PurchaseOrderRealization, error)
	PurchaseOrderCorrections(context.Context) ([]mrp.PurchaseOrderCorrection, error)
}

func New(repo Repository, token string, timeout time.Duration) http.Handler {
	api := http.NewServeMux()
	api.HandleFunc("GET /api/v1/bom", bomHandler(repo, timeout))
	api.HandleFunc("GET /api/v1/production-orders", fetch("wms", timeout, repo.ProductionOrders))
	api.HandleFunc("GET /api/v1/production-orders/statuses", fetch("wms", timeout, repo.ProductionOrderStatuses))
	api.HandleFunc("GET /api/v1/production-orders/traceability", fetch("wms", timeout, repo.ProductionOrderTraceability))
	api.HandleFunc("GET /api/v1/nexo/suppliers", fetch("nexo", timeout, repo.Suppliers))
	api.HandleFunc("GET /api/v1/wms/stock", fetch("wms", timeout, repo.Stock))
	api.HandleFunc("GET /api/v1/wms/lots", fetch("wms", timeout, repo.WMSLots))
	api.HandleFunc("GET /api/v1/nexo/items", fetch("nexo", timeout, repo.Items))
	api.HandleFunc("GET /api/v1/nexo/items/units", fetch("nexo", timeout, repo.ItemUnits))
	api.HandleFunc("GET /api/v1/nexo/lots", fetch("nexo", timeout, repo.Lots))
	api.HandleFunc("GET /api/v1/nexo/purchase-orders", fetch("nexo", timeout, repo.PurchaseOrders))
	api.HandleFunc("GET /api/v1/nexo/purchase-orders/realizations", fetch("nexo", timeout, repo.PurchaseOrderRealizations))
	api.HandleFunc("GET /api/v1/nexo/purchase-orders/corrections", fetch("nexo", timeout, repo.PurchaseOrderCorrections))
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
