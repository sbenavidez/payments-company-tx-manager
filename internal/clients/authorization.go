package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type AuthorizationClient interface {
	Authorize(req *AuthorizationRequest) (*AuthorizationResponse, error)
}

type authorizationClient struct {
	baseURL    string
	httpClient *http.Client
}

type AuthorizationRequest struct {
	TransactionID string                   `json:"transaction_id"`
	Amount        float64                  `json:"amount"`
	Currency      string                   `json:"currency"`
	CardInfo      AuthorizationCardInfo    `json:"card_info"`
	MerchantInfo  AuthorizationMerchantInfo `json:"merchant_info"`
}

type AuthorizationCardInfo struct {
	CardNumber     string `json:"card_number"`
	ExpiryMonth    string `json:"expiry_month"`
	ExpiryYear     string `json:"expiry_year"`
	CVV            string `json:"cvv"`
	CardHolderName string `json:"card_holder_name"`
}

type AuthorizationMerchantInfo struct {
	MerchantID   string `json:"merchant_id"`
	MerchantName string `json:"merchant_name"`
	CategoryCode string `json:"category_code"`
}

type AuthorizationResponse struct {
	ID                string `json:"id"`
	TransactionID     string `json:"transaction_id"`
	Status            string `json:"status"`
	AuthorizationCode string `json:"authorization_code,omitempty"`
	ResponseCode      string `json:"response_code"`
	ResponseMessage   string `json:"response_message"`
	Amount            float64 `json:"amount"`
	Currency          string `json:"currency"`
	NetworkAuthorizer string `json:"network_authorizer"`
}

func NewAuthorizationClient(baseURL string, timeout time.Duration) AuthorizationClient {
	return &authorizationClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *authorizationClient) Authorize(req *AuthorizationRequest) (*AuthorizationResponse, error) {
	jsonBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/authorizations", c.baseURL)
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to call authorization service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		var errResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, fmt.Errorf("authorization failed with status %d: %v", resp.StatusCode, errResp)
	}

	var authResp AuthorizationResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &authResp, nil
}
