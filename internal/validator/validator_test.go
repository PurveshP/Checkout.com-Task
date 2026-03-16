package validator

import (
	"fmt"
	"testing"
	"time"

	"github.com/cko-recruitment/payment-gateway-challenge-go/internal/models"
	"github.com/stretchr/testify/assert"
)

func validRequest() models.PostPaymentRequest {
	return models.PostPaymentRequest{
		CardNumber:  "2222405343248877",
		ExpiryMonth: 12,
		ExpiryYear:  time.Now().Year() + 1,
		Currency:    "GBP",
		Amount:      100,
		Cvv:         "123",
	}
}

func TestValidRequest_IsValid(t *testing.T) {
	errs := ValidatePostPaymentRequest(validRequest())
	assert.True(t, errs.IsValid(), "expected no errors, got: %v", errs)
}

func TestCardNumber(t *testing.T) {
	cases := []struct {
		name      string
		value     string
		wantValid bool
	}{
		{"13 digits (too short)", "1234567890123", false},
		{"14 digits (min)", "12345678901234", true},
		{"16 digits", "2222405343248877", true},
		{"19 digits (max)", "1234567890123456789", true},
		{"20 digits (too long)", "12345678901234567890", false},
		{"contains a letter", "222240534324887X", false},
		{"contains a space", "2222 4053 4324 8877", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := validRequest()
			req.CardNumber = tc.value
			errs := ValidatePostPaymentRequest(req)
			assert.Equal(t, tc.wantValid, errs.IsValid(), "errors: %v", errs)
		})
	}
}

func TestExpiryMonth(t *testing.T) {
	for _, month := range []int{0, 13, -1} {
		t.Run(fmt.Sprintf("invalid month %d", month), func(t *testing.T) {
			req := validRequest()
			req.ExpiryMonth = month
			assert.False(t, ValidatePostPaymentRequest(req).IsValid())
		})
	}
	for _, month := range []int{1, 6, 12} {
		t.Run(fmt.Sprintf("valid month %d", month), func(t *testing.T) {
			req := validRequest()
			req.ExpiryMonth = month
			assert.True(t, ValidatePostPaymentRequest(req).IsValid())
		})
	}
}

func TestExpiryYear_PastYear(t *testing.T) {
	req := validRequest()
	req.ExpiryYear = time.Now().Year() - 1
	assert.False(t, ValidatePostPaymentRequest(req).IsValid())
}

func TestExpiryDate_SameYearPastMonth(t *testing.T) {
	now := time.Now()
	req := validRequest()
	req.ExpiryYear = now.Year()
	req.ExpiryMonth = int(now.Month()) - 1
	if req.ExpiryMonth < 1 {
		req.ExpiryYear = now.Year() - 1
		req.ExpiryMonth = 12
	}
	assert.False(t, ValidatePostPaymentRequest(req).IsValid())
}

func TestExpiryDate_CurrentMonthAndYear_IsValid(t *testing.T) {
	// A card that expires this month is still valid (valid through end of month).
	now := time.Now()
	req := validRequest()
	req.ExpiryYear = now.Year()
	req.ExpiryMonth = int(now.Month())
	assert.True(t, ValidatePostPaymentRequest(req).IsValid())
}

func TestCurrency(t *testing.T) {
	cases := []struct {
		currency  string
		wantValid bool
	}{
		{"USD", true},
		{"GBP", true},
		{"EUR", true},
		{"JPY", false},  // unsupported
		{"GB", false},   // too short
		{"GBPP", false}, // too long
		{"", false},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("currency=%q", tc.currency), func(t *testing.T) {
			req := validRequest()
			req.Currency = tc.currency
			assert.Equal(t, tc.wantValid, ValidatePostPaymentRequest(req).IsValid())
		})
	}
}

func TestAmount(t *testing.T) {
	for _, amount := range []int{0, -1, -100} {
		t.Run(fmt.Sprintf("invalid amount %d", amount), func(t *testing.T) {
			req := validRequest()
			req.Amount = amount
			assert.False(t, ValidatePostPaymentRequest(req).IsValid())
		})
	}
	for _, amount := range []int{1, 100, 1050} {
		t.Run(fmt.Sprintf("valid amount %d", amount), func(t *testing.T) {
			req := validRequest()
			req.Amount = amount
			assert.True(t, ValidatePostPaymentRequest(req).IsValid())
		})
	}
}

func TestCvv(t *testing.T) {
	cases := []struct {
		cvv       string
		wantValid bool
	}{
		{"12", false},    // too short
		{"123", true},    // valid 3-digit
		{"1234", true},   // valid 4-digit
		{"12345", false}, // too long
		{"12X", false},   // non-numeric
		{"", false},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("cvv=%q", tc.cvv), func(t *testing.T) {
			req := validRequest()
			req.Cvv = tc.cvv
			assert.Equal(t, tc.wantValid, ValidatePostPaymentRequest(req).IsValid())
		})
	}
}

func TestMultipleValidationErrors(t *testing.T) {
	req := models.PostPaymentRequest{
		CardNumber:  "abc",
		ExpiryMonth: 13,
		ExpiryYear:  2000,
		Currency:    "XYZ",
		Amount:      -5,
		Cvv:         "1",
	}
	errs := ValidatePostPaymentRequest(req)
	assert.False(t, errs.IsValid())
	assert.GreaterOrEqual(t, len(errs), 5, "expected at least 5 errors, got: %v", errs)
}
