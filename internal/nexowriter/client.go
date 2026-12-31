package nexowriter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/shopspring/decimal"
)

const maxUpstreamBodyBytes = 4 << 20

var ErrInvalidResponse = errors.New("nexo writer invalid response")

type Client struct {
	baseURL    string
	apiKey     string
	timeout    time.Duration
	httpClient *http.Client
}

func NewClient(baseURL, apiKey string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		timeout: timeout,
		httpClient: &http.Client{
			// Prevent X-Api-Key leakage across HTTP redirects.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) Timeout() time.Duration {
	return c.timeout
}

type jsonDecimal struct {
	decimal.Decimal
}

func (d jsonDecimal) MarshalJSON() ([]byte, error) {
	return []byte(d.Decimal.String()), nil
}

type upstreamCreateRequest struct {
	SourceWarehouseSymbol      string                `json:"sourceWarehouseSymbol"`
	DestinationWarehouseSymbol string                `json:"destinationWarehouseSymbol"`
	Items                      []upstreamItemRequest `json:"items"`
	DocumentDate               *string               `json:"documentDate,omitempty"`
	ExternalReference          *string               `json:"externalReference,omitempty"`
	Notes                      *string               `json:"notes,omitempty"`
	CategoryName               *string               `json:"categoryName,omitempty"`
	Status                     *string               `json:"status,omitempty"`
	Subtitle                   *string               `json:"subtitle,omitempty"`
}

type upstreamItemRequest struct {
	Symbol       *string                `json:"symbol,omitempty"`
	AsortymentID *int64                 `json:"asortymentId,omitempty"`
	Quantity     jsonDecimal            `json:"quantity"`
	UnitSymbol   *string                `json:"unitSymbol,omitempty"`
	Description  *string                `json:"description,omitempty"`
	Batches      []upstreamBatchRequest `json:"batches,omitempty"`
}

type upstreamBatchRequest struct {
	DeliveryCode   string      `json:"deliveryCode"`
	Quantity       jsonDecimal `json:"quantity"`
	ExpirationDate *string     `json:"expirationDate,omitempty"`
}

type upstreamCreateResponse struct {
	NexoID                     int64               `json:"nexoId"`
	DocumentNumber             string              `json:"documentNumber"`
	LinkedMMNexoID             *int64              `json:"linkedMmNexoId"`
	LinkedMMDocumentNumber     *string             `json:"linkedMmDocumentNumber"`
	SourceWarehouseSymbol      string              `json:"sourceWarehouseSymbol"`
	DestinationWarehouseSymbol string              `json:"destinationWarehouseSymbol"`
	Status                     string              `json:"status"`
	NetTotal                   decimal.NullDecimal `json:"netTotal"`
	GrossTotal                 decimal.NullDecimal `json:"grossTotal"`
	Currency                   *string             `json:"currency"`
	DocumentDate               *string             `json:"documentDate"`
}

type upstreamOperationResponse struct {
	Status                 string          `json:"status"`
	NexoID                 *int64          `json:"nexoId"`
	DocumentNumber         *string         `json:"documentNumber"`
	LinkedMMNexoID         *int64          `json:"linkedMmNexoId"`
	LinkedMMDocumentNumber *string         `json:"linkedMmDocumentNumber"`
	Error                  json.RawMessage `json:"error"`
	Errors                 json.RawMessage `json:"errors"`
}

func (c *Client) CreateInterWarehouseReceipt(ctx context.Context, req CreateInterWarehouseReceiptRequest, meta RequestMeta) (InterWarehouseReceipt, ResponseMeta, error) {
	payload := toUpstreamCreateRequest(req)
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return InterWarehouseReceipt{}, ResponseMeta{}, fmt.Errorf("encode upstream request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/inter-warehouse-receipts", bytes.NewReader(bodyBytes))
	if err != nil {
		return InterWarehouseReceipt{}, ResponseMeta{}, err
	}
	httpReq.Header.Set("X-Api-Key", c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Idempotency-Key", meta.IdempotencyKey)
	if meta.CorrelationID != "" {
		httpReq.Header.Set("X-Correlation-Id", meta.CorrelationID)
	}

	resp, respBody, err := c.do(httpReq)
	if err != nil {
		return InterWarehouseReceipt{}, ResponseMeta{}, err
	}

	respMeta := responseMetaFromHTTP(resp, meta.CorrelationID)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return InterWarehouseReceipt{}, respMeta, toUpstreamError(resp.StatusCode, respBody, respMeta)
	}

	var raw upstreamCreateResponse
	if err := json.Unmarshal(respBody, &raw); err != nil {
		slog.Error("nexo writer invalid create response", "status", resp.StatusCode)
		return InterWarehouseReceipt{}, respMeta, ErrInvalidResponse
	}

	return InterWarehouseReceipt{
		NexoID:                     raw.NexoID,
		DocumentNumber:             raw.DocumentNumber,
		LinkedMMNexoID:             raw.LinkedMMNexoID,
		LinkedMMDocumentNumber:     raw.LinkedMMDocumentNumber,
		SourceWarehouseSymbol:      raw.SourceWarehouseSymbol,
		DestinationWarehouseSymbol: raw.DestinationWarehouseSymbol,
		Status:                     raw.Status,
		NetTotal:                   raw.NetTotal,
		GrossTotal:                 raw.GrossTotal,
		Currency:                   raw.Currency,
		DocumentDate:               raw.DocumentDate,
	}, respMeta, nil
}

func (c *Client) GetInterWarehouseReceiptOperation(ctx context.Context, idempotencyKey string, meta RequestMeta) (InterWarehouseReceiptOperation, ResponseMeta, error) {
	endpoint := c.baseURL + "/api/v1/inter-warehouse-receipts/operations/" + url.PathEscape(idempotencyKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return InterWarehouseReceiptOperation{}, ResponseMeta{}, err
	}
	httpReq.Header.Set("X-Api-Key", c.apiKey)
	httpReq.Header.Set("Accept", "application/json")
	if meta.CorrelationID != "" {
		httpReq.Header.Set("X-Correlation-Id", meta.CorrelationID)
	}

	resp, respBody, err := c.do(httpReq)
	if err != nil {
		return InterWarehouseReceiptOperation{}, ResponseMeta{}, err
	}

	respMeta := responseMetaFromHTTP(resp, meta.CorrelationID)
	if resp.StatusCode != http.StatusOK {
		return InterWarehouseReceiptOperation{}, respMeta, toUpstreamError(resp.StatusCode, respBody, respMeta)
	}

	var raw upstreamOperationResponse
	if err := json.Unmarshal(respBody, &raw); err != nil {
		slog.Error("nexo writer invalid operation response", "status", resp.StatusCode)
		return InterWarehouseReceiptOperation{}, respMeta, ErrInvalidResponse
	}

	op := InterWarehouseReceiptOperation{
		Status:                 raw.Status,
		NexoID:                 raw.NexoID,
		DocumentNumber:         raw.DocumentNumber,
		LinkedMMNexoID:         raw.LinkedMMNexoID,
		LinkedMMDocumentNumber: raw.LinkedMMDocumentNumber,
		Errors:                 []any{},
	}

	if len(raw.Error) > 0 && string(bytes.TrimSpace(raw.Error)) != "null" {
		if parsed, ok := decodeAndNormalizeJSON(raw.Error); ok {
			op.Error = parsed
		}
	}
	if len(raw.Errors) > 0 && string(bytes.TrimSpace(raw.Errors)) != "null" {
		if parsed, ok := decodeAndNormalizeJSON(raw.Errors); ok {
			if arr, isArr := parsed.([]any); isArr {
				op.Errors = arr
			} else {
				op.Errors = []any{parsed}
			}
		}
	}

	return op, respMeta, nil
}

func (c *Client) do(req *http.Request) (*http.Response, []byte, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxUpstreamBodyBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(body) > maxUpstreamBodyBytes {
		slog.Error("nexo writer response exceeded max size", "status", resp.StatusCode)
		return nil, nil, ErrInvalidResponse
	}
	return resp, body, nil
}

func toUpstreamCreateRequest(req CreateInterWarehouseReceiptRequest) upstreamCreateRequest {
	items := make([]upstreamItemRequest, len(req.Items))
	for i, item := range req.Items {
		uItem := upstreamItemRequest{
			Symbol:       item.Symbol,
			AsortymentID: item.AsortymentID,
			Quantity:     jsonDecimal{Decimal: *item.Quantity},
			UnitSymbol:   item.UnitSymbol,
			Description:  item.Description,
		}
		if item.Batches != nil && len(*item.Batches) > 0 {
			batches := make([]upstreamBatchRequest, len(*item.Batches))
			for j, b := range *item.Batches {
				batches[j] = upstreamBatchRequest{
					DeliveryCode:   b.DeliveryCode,
					Quantity:       jsonDecimal{Decimal: *b.Quantity},
					ExpirationDate: b.ExpirationDate,
				}
			}
			uItem.Batches = batches
		}
		items[i] = uItem
	}

	return upstreamCreateRequest{
		SourceWarehouseSymbol:      req.SourceWarehouseSymbol,
		DestinationWarehouseSymbol: req.DestinationWarehouseSymbol,
		Items:                      items,
		DocumentDate:               req.DocumentDate,
		ExternalReference:          req.ExternalReference,
		Notes:                      req.Notes,
		CategoryName:               req.CategoryName,
		Status:                     req.Status,
		Subtitle:                   req.Subtitle,
	}
}

func responseMetaFromHTTP(resp *http.Response, fallbackCorrelationID string) ResponseMeta {
	corrID := resp.Header.Get("X-Correlation-Id")
	if corrID == "" {
		corrID = fallbackCorrelationID
	}
	return ResponseMeta{
		StatusCode:    resp.StatusCode,
		CorrelationID: corrID,
		RetryAfter:    resp.Header.Get("Retry-After"),
	}
}

func toUpstreamError(status int, body []byte, meta ResponseMeta) *UpstreamError {
	// Never forward upstream 401/403 directly as client auth errors;
	// client already passed apiMRP Bearer auth, so this is a bridge config/network issue.
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		slog.Error("nexo writer authentication or allowlist error", "upstream_status", status)
		return &UpstreamError{
			StatusCode:    http.StatusBadGateway,
			Code:          "nexo_writer_auth_error",
			Body:          map[string]any{"error": "nexo_writer_auth_error"},
			CorrelationID: meta.CorrelationID,
		}
	}

	fallbackCode := fallbackErrorCode(status)
	normalized := map[string]any{}

	if parsed, ok := decodeAndNormalizeJSON(body); ok {
		if m, isMap := parsed.(map[string]any); isMap {
			normalized = m
		}
	}

	if nestedErr, isMap := normalized["error"].(map[string]any); isMap {
		code := extractErrorCode(nestedErr, fallbackCode)
		if _, exists := normalized["error_details"]; !exists {
			normalized["error_details"] = nestedErr
		}
		normalized["error"] = code
		return &UpstreamError{
			StatusCode:    status,
			Code:          code,
			Body:          normalized,
			RetryAfter:    meta.RetryAfter,
			CorrelationID: meta.CorrelationID,
		}
	}

	code := extractErrorCode(normalized, fallbackCode)
	normalized["error"] = code

	return &UpstreamError{
		StatusCode:    status,
		Code:          code,
		Body:          normalized,
		RetryAfter:    meta.RetryAfter,
		CorrelationID: meta.CorrelationID,
	}
}

func fallbackErrorCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "invalid_request"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusUnprocessableEntity:
		return "unprocessable_entity"
	case http.StatusTooManyRequests:
		return "rate_limited"
	case http.StatusServiceUnavailable:
		return "nexo_writer_unavailable"
	default:
		return "nexo_writer_error"
	}
}

func extractErrorCode(m map[string]any, fallback string) string {
	for _, key := range []string{"error", "code", "error_code", "status"} {
		if v, ok := m[key].(string); ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return fallback
}

func decodeAndNormalizeJSON(data []byte) (any, bool) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, false
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, false
	}
	return normalizeValue(v), true
}

func normalizeValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			out[toSnakeCase(k)] = normalizeValue(item)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = normalizeValue(item)
		}
		return out
	default:
		return v
	}
}

func toSnakeCase(s string) string {
	runes := []rune(s)
	if len(runes) == 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 4)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 {
				prev := runes[i-1]
				nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
				if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextIsLower) {
					b.WriteByte('_')
				}
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
