package validator

import (
	"fmt"
	"time"
	"unicode"

	"github.com/cko-recruitment/payment-gateway-challenge-go/internal/models"
)

type ValidatorErrors []string

func (v ValidatorErrors) IsValid() bool {
	return len(v) == 0
}

func (v ValidatorErrors) Error() string {
	return fmt.Sprintf("validation failed: %v", []string(v))
}

func ValidatePostPaymentRequest(req models.PostPaymentRequest) ValidatorErrors {
	var errors ValidatorErrors

	validateCardNumber(req.CardNumber, &errors)
	validateExpiryDate(req.ExpiryMonth, req.ExpiryYear, &errors)
	validateCurrency(req.Currency, &errors)
	validateAmount(req.Amount, &errors)
	validateCvv(req.Cvv, &errors)
	return errors
}

func validateCardNumber(cardNumber string, errors *ValidatorErrors) {
	lenght := len(cardNumber)
	if lenght < 14 || lenght > 19 {
		*errors = append(*errors, "length must be between 14 and 19 digits")
		return
	}
	for _, char := range cardNumber {
		if !unicode.IsDigit(char) {
			*errors = append(*errors, "invalid character, only numeric characters allowed")
			return
		}
	}
}

func validateExpiryDate(month, year int, errors *ValidatorErrors) {
	if month < 1 || month > 12 {
		*errors = append(*errors, "month must be between 1 and 12")
		return
	}

	currentYear, currentMonth, _ := time.Now().UTC().Date()
	if year < currentYear {
		*errors = append(*errors, "year must be n future")
		return
	}
	if year == currentYear && month < int(currentMonth) {
		*errors = append(*errors, "expired card")
		return
	}
}

func validateCurrency(currency string, errors *ValidatorErrors) {
	if len(currency) != 3 {
		*errors = append(*errors, "currency must be 3 digits")
		return
	}
	if !models.SupportedCurrencies[currency] {
		*errors = append(*errors, "currency is not supported")
		return
	}
}

func validateAmount(amount int, errors *ValidatorErrors) {
	if amount <= 0 {
		*errors = append(*errors, "amount must be greater than zero")
		return
	}
}

func validateCvv(cvv string, errors *ValidatorErrors) {
	length := len(cvv)
	if length < 3 || length > 4 {
		*errors = append(*errors, "cvv must be between 3 and 4 digits")
		return
	}
	for _, char := range cvv {
		if !unicode.IsDigit(char) {
			*errors = append(*errors, "invalid character, only numeric characters allowed")
			return
		}
	}
}
