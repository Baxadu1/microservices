package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

type PaymentClient struct {
	client  *http.Client
	baseURL string
}

func NewPaymentClient(client *http.Client, baseURL string) *PaymentClient {
	return &PaymentClient{client: client, baseURL: baseURL}
}

func (pc *PaymentClient) AuthorizePayment(ctx context.Context, orderID string, amount int64) (string, string, error) {

	reqBody := map[string]interface{}{
		"order_id": orderID,
		"amount":   amount,
	}
	body, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, "POST", pc.baseURL+"/payments", bytes.NewBuffer(body))
	if err != nil {
		return "", "Failed", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := pc.client.Do(req)
	if err != nil {
		return "", "Failed", err
	}
	defer resp.Body.Close()

	var result struct {
		ID            string `json:"id"`
		TransactionID string `json:"transaction_id"`
		Status        string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "Failed", err
	}

	return result.TransactionID, result.Status, nil
}
