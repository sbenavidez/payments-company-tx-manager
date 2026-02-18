package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type CurrencyConverterClient interface {
	ConvertCurrency(transactionID string, amount float64, sourceCurrency, targetCurrency string) (*ConversionResponse, error)
}

type currencyConverterClient struct {
	baseURL    string
	httpClient *http.Client
}

type ConversionRequest struct {
	TransactionID  string  `json:"transaction_id"`
	Amount         float64 `json:"amount"`
	SourceCurrency string  `json:"source_currency"`
	TargetCurrency string  `json:"target_currency"`
	RequestSource  string  `json:"request_source"`
}

type ConversionResponse struct {
	ID               string  `json:"id"`
	TransactionID    string  `json:"transaction_id"`
	OriginalAmount   float64 `json:"original_amount"`
	OriginalCurrency string  `json:"original_currency"`
	ConvertedAmount  float64 `json:"converted_amount"`
	TargetCurrency   string  `json:"target_currency"`
	ExchangeRate     float64 `json:"exchange_rate"`
	Status           string  `json:"status"`
	ErrorMessage     string  `json:"error_message,omitempty"`
}

func NewCurrencyConverterClient(baseURL string, timeout time.Duration) CurrencyConverterClient {
	return &currencyConverterClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *currencyConverterClient) ConvertCurrency(transactionID string, amount float64, sourceCurrency, targetCurrency string) (*ConversionResponse, error) {
	reqBody := ConversionRequest{
		TransactionID:  transactionID,
		Amount:         amount,
		SourceCurrency: sourceCurrency,
		TargetCurrency: targetCurrency,
		RequestSource:  "tx-manager",
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/conversions", c.baseURL)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call currency converter: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, fmt.Errorf("currency conversion failed with status %d: %v", resp.StatusCode, errResp)
	}

	var conversionResp ConversionResponse
	if err := json.NewDecoder(resp.Body).Decode(&conversionResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &conversionResp, nil
}
