package bankclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type BankRequest struct {
	CardNumber string `json:"card_number"`
	ExpiryDate string `json:"expiry_date"` // MM/YYYY format
	Currency   string `json:"currency"`
	Amount     int    `json:"amount"`
	Cvv        string `json:"cvv"`
}

type BankResponse struct {
	Authorized        bool   `json:"authorized"`
	AuthorizationCode string `json:"authorization_code"`
}

// BankClient is the interface for communicating with the acquiring bank
type BankClient interface {
	ProcessPayment(req BankRequest) (BankResponse, error)
}

type HttpBankClient struct {
	baseUrl    string
	httpClient *http.Client
}

func NewHttpBankClient(baseURL string) *HttpBankClient {
	return &HttpBankClient{
		baseUrl: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// ProcessPayment sends the payment request to the bank and returns the result.
func (client *HttpBankClient) ProcessPayment(req BankRequest) (BankResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return BankResponse{}, fmt.Errorf("bank client: error marshalling bank request: %w", err)
	}

	//fmt.Printf("bank request body: %s\n", string(body))

	httpResp, err := http.NewRequest(http.MethodPost, client.baseUrl+"/payments", bytes.NewBuffer(body))
	if err != nil {
		return BankResponse{}, fmt.Errorf("bank client: error processing bank request: %w", err)
	}
	httpResp.Header.Set("Content-Type", "application/json")
	resp, err := client.httpClient.Do(httpResp)
	if err != nil {
		return BankResponse{}, fmt.Errorf("bank client: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return BankResponse{}, fmt.Errorf("bank client: unexpected status code: %d", resp.StatusCode)
	}

	var response BankResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return BankResponse{}, fmt.Errorf("bank client: error unmarshalling bank response: %w", err)
	}

	return response, nil
}
