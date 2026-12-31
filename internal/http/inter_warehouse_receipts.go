package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"

	"mrp-erp-api/internal/nexowriter"
)

const (
	maxWriteBodyBytes       = 2 << 20
	defaultNexoWriterPeriod = 180 * time.Second
)

func createInterWarehouseReceiptHandler(writer NexoWriter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if writer == nil {
			writeError(w, http.StatusServiceUnavailable, "nexo_writer_not_configured")
			return
		}

		idemValues := r.Header.Values("Idempotency-Key")
		if len(idemValues) != 1 || !nexowriter.ValidateToken(idemValues[0]) {
			writeError(w, http.StatusBadRequest, "invalid_idempotency_key")
			return
		}
		idempotencyKey := idemValues[0]

		corrID, ok := parseOptionalCorrelationID(r)
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid_correlation_id")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxWriteBodyBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()

		var req nexowriter.CreateInterWarehouseReceiptRequest
		if err := dec.Decode(&req); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "request_too_large")
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error":   "invalid_request",
				"message": err.Error(),
			})
			return
		}
		if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error":   "invalid_request",
				"message": "request body must contain a single JSON object",
			})
			return
		}

		if validationErrs := req.Validate(); len(validationErrs) > 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error":  "validation_error",
				"errors": validationErrs,
			})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), writerTimeout(writer))
		defer cancel()

		res, meta, err := writer.CreateInterWarehouseReceipt(ctx, req, nexowriter.RequestMeta{
			IdempotencyKey: idempotencyKey,
			CorrelationID:  corrID,
		})
		if err != nil {
			writeNexoWriterError(w, ctx, err, corrID)
			return
		}

		if meta.CorrelationID != "" {
			w.Header().Set("X-Correlation-Id", meta.CorrelationID)
		}
		status := meta.StatusCode
		if status == 0 {
			status = http.StatusCreated
		}
		writeJSON(w, status, res)
	}
}

func getInterWarehouseReceiptOperationHandler(writer NexoWriter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if writer == nil {
			writeError(w, http.StatusServiceUnavailable, "nexo_writer_not_configured")
			return
		}

		idempotencyKey := r.PathValue("idempotencyKey")
		if !nexowriter.ValidateToken(idempotencyKey) {
			writeError(w, http.StatusBadRequest, "invalid_idempotency_key")
			return
		}

		corrID, ok := parseOptionalCorrelationID(r)
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid_correlation_id")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), writerTimeout(writer))
		defer cancel()

		op, meta, err := writer.GetInterWarehouseReceiptOperation(ctx, idempotencyKey, nexowriter.RequestMeta{
			CorrelationID: corrID,
		})
		if err != nil {
			writeNexoWriterError(w, ctx, err, corrID)
			return
		}

		if meta.CorrelationID != "" {
			w.Header().Set("X-Correlation-Id", meta.CorrelationID)
		}
		writeJSON(w, http.StatusOK, op)
	}
}

func parseOptionalCorrelationID(r *http.Request) (string, bool) {
	values := r.Header.Values("X-Correlation-Id")
	if len(values) == 0 {
		return "", true
	}
	if len(values) != 1 || !nexowriter.ValidateToken(values[0]) {
		return "", false
	}
	return values[0], true
}

func writerTimeout(writer NexoWriter) time.Duration {
	if t := writer.Timeout(); t > 0 {
		return t
	}
	return defaultNexoWriterPeriod
}

func writeNexoWriterError(w http.ResponseWriter, ctx context.Context, err error, corrID string) {
	var upErr *nexowriter.UpstreamError
	if errors.As(err, &upErr) {
		if upErr.CorrelationID != "" {
			w.Header().Set("X-Correlation-Id", upErr.CorrelationID)
		} else if corrID != "" {
			w.Header().Set("X-Correlation-Id", corrID)
		}
		if upErr.RetryAfter != "" {
			w.Header().Set("Retry-After", upErr.RetryAfter)
		}
		writeJSON(w, upErr.StatusCode, upErr.Body)
		return
	}

	if corrID != "" {
		w.Header().Set("X-Correlation-Id", corrID)
	}

	var netErr net.Error
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		writeError(w, http.StatusGatewayTimeout, "nexo_writer_timeout")
	case errors.Is(err, nexowriter.ErrInvalidResponse):
		writeError(w, http.StatusBadGateway, "nexo_writer_invalid_response")
	default:
		slog.Error("nexo writer request failed", "error", err)
		writeError(w, http.StatusServiceUnavailable, "nexo_writer_unavailable")
	}
}
