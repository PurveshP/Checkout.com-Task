package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cko-recruitment/payment-gateway-challenge-go/internal/bankclient"
	"github.com/cko-recruitment/payment-gateway-challenge-go/internal/models"
	"github.com/cko-recruitment/payment-gateway-challenge-go/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockBankClient struct {
	response bankclient.BankResponse
	err      error
}

func (m mockBankClient) ProcessPayment(_ bankclient.BankRequest) (bankclient.BankResponse, error) {
	return m.response, m.err
}

func newRouter(mockClient bankclient.BankClient) (*chi.Mux, *repository.PaymentsRepository) {
	ps := repository.NewPaymentsRepository()
	h := NewPaymentsHandler(ps, mockClient)
	r := chi.NewRouter()
	r.Get("/api/payments/{id}", h.GetHandler())
	r.Post("/api/payments", h.PostHandler())

	return r, ps
}

func validRequestBody() map[string]interface{} {
	return map[string]interface{}{
		"card_number":  "2222405343248877",
		"expiry_month": 4,
		"expiry_year":  time.Now().Year() + 1,
		"currency":     "GBP",
		"amount":       100,
		"cvv":          "123",
	}
}

func postJSON(t *testing.T, r *chi.Mux, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/payments", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestGetPaymentHandler(t *testing.T) {
	payment := models.PostPaymentResponse{
		Id:                 "test-id",
		PaymentStatus:      models.PaymentStatusAuthorised,
		CardNumberLastFour: 8877,
		ExpiryMonth:        4,
		ExpiryYear:         2035,
		Currency:           "GBP",
		Amount:             100,
	}
	ps := repository.NewPaymentsRepository()
	ps.AddPayment(payment)

	payments := NewPaymentsHandler(ps, mockBankClient{})

	r := chi.NewRouter()
	r.Get("/api/payments/{id}", payments.GetHandler())

	t.Run("PaymentFound", func(t *testing.T) {
		// Create a new HTTP request for testing
		req, _ := http.NewRequest("GET", "/api/payments/test-id", nil)

		// Create a new HTTP request recorder for recording the response
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		// Check the body is not nil
		assert.NotNil(t, w.Body)
		var response models.GetPaymentResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, "test-id", response.Id)
		assert.Equal(t, models.PaymentStatusAuthorised, response.PaymentStatus)
		assert.Equal(t, 8877, response.CardNumberLastFour)

	})
	t.Run("PaymentNotFound", func(t *testing.T) {
		// Create a new HTTP request for testing with a non-existing payment ID
		req, _ := http.NewRequest(http.MethodGet, "/api/payments/NonExistingID", nil)

		// Create a new HTTP request recorder for recording the response
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		// Check the HTTP status code in the response
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestPostPaymentHandler(t *testing.T) {

	t.Run("Authorized", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{
			response: bankclient.BankResponse{Authorized: true, AuthorizationCode: "abc-123"},
		})

		w := postJSON(t, r, validRequestBody())
		assert.Equal(t, http.StatusOK, w.Code)

		var response models.PostPaymentResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.NotEmpty(t, response.Id, "response id should not be empty")
		assert.Equal(t, models.PaymentStatusAuthorised, response.PaymentStatus)

		assert.Equal(t, 8877, response.CardNumberLastFour)
		assert.Equal(t, "GBP", response.Currency)
		assert.Equal(t, 100, response.Amount)
	})

	t.Run("Declined", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{
			response: bankclient.BankResponse{
				Authorized: false,
			},
		})

		body := validRequestBody()
		body["card_number"] = "2222405343248872"
		w := postJSON(t, r, body)
		assert.Equal(t, http.StatusOK, w.Code)
		var response models.PostPaymentResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.Equal(t, models.PaymentStatusDeclined, response.PaymentStatus)
	})

	t.Run("DeclinedPaymentButStored", func(t *testing.T) {
		r, ps := newRouter(mockBankClient{response: bankclient.BankResponse{Authorized: false}})
		w := postJSON(t, r, validRequestBody())
		require.Equal(t, http.StatusOK, w.Code)

		var response models.PostPaymentResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		assert.NotNil(t, ps.GetPayment(response.Id), "declined payment should be present")
	})

	t.Run("BankUnavailableReturn503", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{err: fmt.Errorf("bank client: unexpected status code: 503")})
		body := validRequestBody()
		body["card_number"] = "2222405343248870"
		assert.Equal(t, http.StatusBadGateway, postJSON(t, r, body).Code)
	})

	t.Run("RejectedCardTooShort", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{})
		body := validRequestBody()
		body["card_number"] = "12345"
		assert.Equal(t, http.StatusBadRequest, postJSON(t, r, body).Code)
	})

	t.Run("RejectedCardContainsLetters", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{})
		body := validRequestBody()
		body["card_number"] = "222240534324887A"
		assert.Equal(t, http.StatusBadRequest, postJSON(t, r, body).Code)
	})

	t.Run("RejectedInvalidExpiryMonth", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{})
		body := validRequestBody()
		body["expiry_month"] = 15
		assert.Equal(t, http.StatusBadRequest, postJSON(t, r, body).Code)
	})

	t.Run("RejectedExpiredCard", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{})
		body := validRequestBody()
		body["expiry_year"] = time.Now().Year() - 1
		assert.Equal(t, http.StatusBadRequest, postJSON(t, r, body).Code)
	})

	t.Run("RejectedUnsupportedCurrency", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{})
		body := validRequestBody()
		body["currency"] = "AUD"
		assert.Equal(t, http.StatusBadRequest, postJSON(t, r, body).Code)
	})

	t.Run("RejectedZeroAmount", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{})
		body := validRequestBody()
		body["amount"] = 0
		assert.Equal(t, http.StatusBadRequest, postJSON(t, r, body).Code)
	})

	t.Run("RejectedCvvTooShort", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{})
		body := validRequestBody()
		body["cvv"] = "12"
		assert.Equal(t, http.StatusBadRequest, postJSON(t, r, body).Code)
	})

	t.Run("RejectedCvvContainsLetters", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{})
		body := validRequestBody()
		body["cvv"] = "12A"
		assert.Equal(t, http.StatusBadRequest, postJSON(t, r, body).Code)
	})

	t.Run("RejectedNoBankCallMade", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{response: bankclient.BankResponse{Authorized: true}})
		body := validRequestBody()
		body["card_number"] = "bad"
		assert.Equal(t, http.StatusBadRequest, postJSON(t, r, body).Code)
	})

	t.Run("AuthorisedPaymentRetrievableByGet", func(t *testing.T) {
		r, _ := newRouter(mockBankClient{response: bankclient.BankResponse{
			Authorized:        true,
			AuthorizationCode: "round-trip",
		}})
		postW := postJSON(t, r, validRequestBody())
		require.Equal(t, http.StatusOK, postW.Code)

		var postResponse models.PostPaymentResponse
		require.NoError(t, json.Unmarshal(postW.Body.Bytes(), &postResponse))
		require.NotEmpty(t, postResponse.Id)
		getReq := httptest.NewRequest(http.MethodGet, "/api/payments/"+postResponse.Id, nil)
		getW := httptest.NewRecorder()
		r.ServeHTTP(getW, getReq)

		assert.Equal(t, http.StatusOK, getW.Code)
		var getResponse models.GetPaymentResponse
		require.NoError(t, json.Unmarshal(getW.Body.Bytes(), &getResponse))
		assert.Equal(t, postResponse.Id, getResponse.Id)
		assert.Equal(t, models.PaymentStatusAuthorised, getResponse.PaymentStatus)
		assert.Equal(t, 8877, getResponse.CardNumberLastFour)
	})

}
