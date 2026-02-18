package models

import (
	"time"
)

type TransactionStatus string

const (
	StatusPending     TransactionStatus = "PENDING"
	StatusValidating  TransactionStatus = "VALIDATING"
	StatusConverting  TransactionStatus = "CONVERTING"
	StatusAuthorizing TransactionStatus = "AUTHORIZING"
	StatusApproved    TransactionStatus = "APPROVED"
	StatusDeclined    TransactionStatus = "DECLINED"
	StatusFailed      TransactionStatus = "FAILED"
)

type Transaction struct {
	ID                  string            `gorm:"primaryKey;type:varchar(36)" json:"id"`
	MerchantID          string            `gorm:"type:varchar(50);index;not null" json:"merchant_id"`
	MerchantName        string            `gorm:"type:varchar(100)" json:"merchant_name"`
	MerchantCategoryCode string           `gorm:"type:varchar(10)" json:"merchant_category_code"`
	OriginalAmount      float64           `gorm:"type:decimal(15,4);not null" json:"original_amount"`
	OriginalCurrency    string            `gorm:"type:varchar(3);not null" json:"original_currency"`
	ConvertedAmount     float64           `gorm:"type:decimal(15,4)" json:"converted_amount"`
	ConvertedCurrency   string            `gorm:"type:varchar(3);default:'USD'" json:"converted_currency"`
	ExchangeRate        float64           `gorm:"type:decimal(15,8)" json:"exchange_rate"`
	CardNumber          string            `gorm:"type:varchar(19);not null" json:"-"`
	CardNumberMasked    string            `gorm:"type:varchar(19)" json:"card_number_masked"`
	CardExpiry          string            `gorm:"type:varchar(7);not null" json:"-"`
	CardHolderName      string            `gorm:"type:varchar(100)" json:"card_holder_name"`
	Status              TransactionStatus `gorm:"type:varchar(30);not null;default:'PENDING';index" json:"status"`
	ConversionID        string            `gorm:"type:varchar(36)" json:"conversion_id,omitempty"`
	AuthorizationID     string            `gorm:"type:varchar(36)" json:"authorization_id,omitempty"`
	AuthorizationCode   string            `gorm:"type:varchar(10)" json:"authorization_code,omitempty"`
	ResponseCode        string            `gorm:"type:varchar(5)" json:"response_code"`
	ResponseMessage     string            `gorm:"type:varchar(255)" json:"response_message"`
	ErrorMessage        string            `gorm:"type:varchar(500)" json:"error_message,omitempty"`
	RequestTimestamp    time.Time         `gorm:"not null;index" json:"request_timestamp"`
	CompletedTimestamp  *time.Time        `json:"completed_timestamp,omitempty"`
	CreatedAt           time.Time         `json:"created_at"`
	UpdatedAt           time.Time         `json:"updated_at"`
}

type TransactionRequest struct {
	MerchantInfo MerchantInfo `json:"merchant_info" binding:"required"`
	Amount       float64      `json:"amount" binding:"required,gt=0"`
	Currency     string       `json:"currency" binding:"required,len=3"`
	CardInfo     CardInfo     `json:"card_info" binding:"required"`
}

type MerchantInfo struct {
	MerchantID   string `json:"merchant_id" binding:"required"`
	MerchantName string `json:"merchant_name" binding:"required"`
	CategoryCode string `json:"category_code"`
}

type CardInfo struct {
	CardNumber     string `json:"card_number" binding:"required,min=13,max=19"`
	ExpiryMonth    string `json:"expiry_month" binding:"required,len=2"`
	ExpiryYear     string `json:"expiry_year" binding:"required,len=4"`
	CVV            string `json:"cvv" binding:"required,min=3,max=4"`
	CardHolderName string `json:"card_holder_name" binding:"required"`
}

type TransactionResponse struct {
	ID                string            `json:"id"`
	MerchantID        string            `json:"merchant_id"`
	MerchantName      string            `json:"merchant_name"`
	OriginalAmount    float64           `json:"original_amount"`
	OriginalCurrency  string            `json:"original_currency"`
	ConvertedAmount   float64           `json:"converted_amount,omitempty"`
	ConvertedCurrency string            `json:"converted_currency,omitempty"`
	ExchangeRate      float64           `json:"exchange_rate,omitempty"`
	CardNumberMasked  string            `json:"card_number_masked"`
	CardHolderName    string            `json:"card_holder_name"`
	Status            TransactionStatus `json:"status"`
	AuthorizationCode string            `json:"authorization_code,omitempty"`
	ResponseCode      string            `json:"response_code"`
	ResponseMessage   string            `json:"response_message"`
	ErrorMessage      string            `json:"error_message,omitempty"`
	RequestTimestamp  time.Time         `json:"request_timestamp"`
	CompletedTimestamp *time.Time       `json:"completed_timestamp,omitempty"`
}

func (t *Transaction) ToResponse() *TransactionResponse {
	return &TransactionResponse{
		ID:                t.ID,
		MerchantID:        t.MerchantID,
		MerchantName:      t.MerchantName,
		OriginalAmount:    t.OriginalAmount,
		OriginalCurrency:  t.OriginalCurrency,
		ConvertedAmount:   t.ConvertedAmount,
		ConvertedCurrency: t.ConvertedCurrency,
		ExchangeRate:      t.ExchangeRate,
		CardNumberMasked:  t.CardNumberMasked,
		CardHolderName:    t.CardHolderName,
		Status:            t.Status,
		AuthorizationCode: t.AuthorizationCode,
		ResponseCode:      t.ResponseCode,
		ResponseMessage:   t.ResponseMessage,
		ErrorMessage:      t.ErrorMessage,
		RequestTimestamp:  t.RequestTimestamp,
		CompletedTimestamp: t.CompletedTimestamp,
	}
}

func MaskCardNumber(cardNumber string) string {
	if len(cardNumber) < 8 {
		return "****"
	}
	return cardNumber[:4] + "****" + cardNumber[len(cardNumber)-4:]
}

type TransactionStatusLog struct {
	ID            string            `gorm:"primaryKey;type:varchar(36)" json:"id"`
	TransactionID string            `gorm:"type:varchar(36);index;not null" json:"transaction_id"`
	PreviousStatus TransactionStatus `gorm:"type:varchar(30)" json:"previous_status"`
	NewStatus     TransactionStatus `gorm:"type:varchar(30);not null" json:"new_status"`
	Message       string            `gorm:"type:varchar(500)" json:"message,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
}
