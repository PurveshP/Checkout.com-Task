package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/cko-recruitment/payment-gateway-challenge-go/internal/bankclient"
	"github.com/cko-recruitment/payment-gateway-challenge-go/internal/models"
	"github.com/cko-recruitment/payment-gateway-challenge-go/internal/repository"
	"github.com/cko-recruitment/payment-gateway-challenge-go/internal/validator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// errorResponse is a simple JSON error body returned to the caller.
type errorResponse struct {
	Error string `json:"error"`
}
type PaymentsHandler struct {
	storage    *repository.PaymentsRepository
	bankClient bankclient.BankClient
}

func NewPaymentsHandler(storage *repository.PaymentsRepository, bankClient bankclient.BankClient) *PaymentsHandler {
	return &PaymentsHandler{
		storage:    storage,
		bankClient: bankClient,
	}
}

// GetHandler returns an http.HandlerFunc that handles HTTP GET requests.
// It retrieves a payment record by its ID from the storage.
// The ID is expected to be part of the URL.
func (h *PaymentsHandler) GetHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		payment := h.storage.GetPayment(id)

		if payment != nil {
			writeJSON(w, http.StatusOK, payment)
		} else {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: fmt.Sprintf("payment with id %q not found", id)})
		}
	}
}

// PostHandler returns an http.HandlerFunc that handles HTTP POST requests.
// It validates the request, calls the acquiring bank, stores and returns the result.
func (h PaymentsHandler) PostHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req models.PostPaymentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "Invalid request"})
			return
		}

		validationErrors := validator.ValidatePostPaymentRequest(req)
		if !validationErrors.IsValid() {
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Error: fmt.Sprintf("request rejected: %s", validationErrors.Error()),
			})
			return
		}

		bankReq := bankclient.BankRequest{
			CardNumber: req.CardNumber,
			ExpiryDate: fmt.Sprintf("%02d/%d", req.ExpiryMonth, req.ExpiryYear),
			Currency:   req.Currency,
			Amount:     req.Amount,
			Cvv:        req.Cvv,
		}

		bankResp, err := h.bankClient.ProcessPayment(bankReq)
		if err != nil {
			//fmt.Printf("bank error: %v\n", err)
			writeJSON(w, http.StatusBadGateway, errorResponse{
				Error: "bank service unavailable",
			})
			return
		}

		status := models.PaymentStatusDeclined
		if bankResp.Authorized {
			status = models.PaymentStatusAuthorized
		}

		payment := models.PostPaymentResponse{
			Id:                 uuid.New().String(),
			PaymentStatus:      status,
			CardNumberLastFour: LastFourDigits(req.CardNumber),
			ExpiryMonth:        req.ExpiryMonth,
			ExpiryYear:         req.ExpiryYear,
			Currency:           req.Currency,
			Amount:             req.Amount,
		}

		h.storage.AddPayment(payment)

		writeJSON(w, http.StatusOK, payment)
	}
}

func LastFourDigits(cardNumber string) int {
	last4 := cardNumber[len(cardNumber)-4:]
	value, _ := strconv.Atoi(last4)
	return value
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
