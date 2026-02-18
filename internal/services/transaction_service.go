package services

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/payments-company/tx-manager/internal/clients"
	"github.com/payments-company/tx-manager/internal/models"
	"github.com/payments-company/tx-manager/internal/repository"
)

type TransactionService interface {
	ProcessTransaction(req *models.TransactionRequest) (*models.TransactionResponse, error)
	GetTransaction(id string) (*models.TransactionResponse, error)
	GetTransactionHistory(id string) ([]models.TransactionStatusLog, error)
	ListTransactions(page, pageSize int) ([]models.TransactionResponse, int64, error)
	ListTransactionsByMerchant(merchantID string, page, pageSize int) ([]models.TransactionResponse, int64, error)
}

type transactionService struct {
	repo            repository.TransactionRepository
	currencyClient  clients.CurrencyConverterClient
	authClient      clients.AuthorizationClient
	validMerchants  map[string]bool
}

func NewTransactionService(
	repo repository.TransactionRepository,
	currencyClient clients.CurrencyConverterClient,
	authClient clients.AuthorizationClient,
) TransactionService {
	return &transactionService{
		repo:           repo,
		currencyClient: currencyClient,
		authClient:     authClient,
		validMerchants: loadValidMerchants(),
	}
}

func loadValidMerchants() map[string]bool {
	return map[string]bool{
		"MERCHANT001": true,
		"MERCHANT002": true,
		"MERCHANT003": true,
		"MERCHANT004": true,
		"MERCHANT005": true,
		"TEST_MERCHANT": true,
	}
}

func (s *transactionService) ProcessTransaction(req *models.TransactionRequest) (*models.TransactionResponse, error) {
	now := time.Now().UTC()

	tx := &models.Transaction{
		ID:                   uuid.New().String(),
		MerchantID:           req.MerchantInfo.MerchantID,
		MerchantName:         req.MerchantInfo.MerchantName,
		MerchantCategoryCode: req.MerchantInfo.CategoryCode,
		OriginalAmount:       req.Amount,
		OriginalCurrency:     strings.ToUpper(req.Currency),
		CardNumber:           req.CardInfo.CardNumber,
		CardNumberMasked:     models.MaskCardNumber(req.CardInfo.CardNumber),
		CardExpiry:           fmt.Sprintf("%s/%s", req.CardInfo.ExpiryMonth, req.CardInfo.ExpiryYear),
		CardHolderName:       req.CardInfo.CardHolderName,
		Status:               models.StatusPending,
		RequestTimestamp:     now,
	}

	if err := s.repo.Create(tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction record: %w", err)
	}
	s.logStatusChange(tx.ID, "", models.StatusPending, "Transaction created")

	if err := s.updateStatus(tx, models.StatusValidating, "Starting validation"); err != nil {
		return s.failTransaction(tx, "Failed to update status", err)
	}

	if err := s.validateTransaction(req); err != nil {
		return s.failTransaction(tx, err.Error(), err)
	}

	var amountToAuthorize float64
	var currencyToAuthorize string

	if tx.OriginalCurrency != "USD" {
		if err := s.updateStatus(tx, models.StatusConverting, "Converting currency to USD"); err != nil {
			return s.failTransaction(tx, "Failed to update status", err)
		}

		convResp, err := s.currencyClient.ConvertCurrency(
			tx.ID,
			tx.OriginalAmount,
			tx.OriginalCurrency,
			"USD",
		)
		if err != nil {
			return s.failTransaction(tx, "Currency conversion failed", err)
		}

		if convResp.Status != "COMPLETED" {
			return s.failTransaction(tx, fmt.Sprintf("Currency conversion failed: %s", convResp.ErrorMessage), nil)
		}

		tx.ConversionID = convResp.ID
		tx.ConvertedAmount = convResp.ConvertedAmount
		tx.ConvertedCurrency = convResp.TargetCurrency
		tx.ExchangeRate = convResp.ExchangeRate
		s.repo.Update(tx)

		amountToAuthorize = convResp.ConvertedAmount
		currencyToAuthorize = "USD"
	} else {
		tx.ConvertedAmount = tx.OriginalAmount
		tx.ConvertedCurrency = "USD"
		tx.ExchangeRate = 1.0
		s.repo.Update(tx)

		amountToAuthorize = tx.OriginalAmount
		currencyToAuthorize = "USD"
	}

	if err := s.updateStatus(tx, models.StatusAuthorizing, "Authorizing transaction"); err != nil {
		return s.failTransaction(tx, "Failed to update status", err)
	}

	authReq := &clients.AuthorizationRequest{
		TransactionID: tx.ID,
		Amount:        amountToAuthorize,
		Currency:      currencyToAuthorize,
		CardInfo: clients.AuthorizationCardInfo{
			CardNumber:     req.CardInfo.CardNumber,
			ExpiryMonth:    req.CardInfo.ExpiryMonth,
			ExpiryYear:     req.CardInfo.ExpiryYear,
			CVV:            req.CardInfo.CVV,
			CardHolderName: req.CardInfo.CardHolderName,
		},
		MerchantInfo: clients.AuthorizationMerchantInfo{
			MerchantID:   req.MerchantInfo.MerchantID,
			MerchantName: req.MerchantInfo.MerchantName,
			CategoryCode: req.MerchantInfo.CategoryCode,
		},
	}

	authResp, err := s.authClient.Authorize(authReq)
	if err != nil {
		return s.failTransaction(tx, "Authorization request failed", err)
	}

	tx.AuthorizationID = authResp.ID
	tx.AuthorizationCode = authResp.AuthorizationCode
	tx.ResponseCode = authResp.ResponseCode
	tx.ResponseMessage = authResp.ResponseMessage

	completedTime := time.Now().UTC()
	tx.CompletedTimestamp = &completedTime

	if authResp.Status == "APPROVED" {
		tx.Status = models.StatusApproved
		s.logStatusChange(tx.ID, string(models.StatusAuthorizing), models.StatusApproved, "Transaction approved")
	} else {
		tx.Status = models.StatusDeclined
		s.logStatusChange(tx.ID, string(models.StatusAuthorizing), models.StatusDeclined, fmt.Sprintf("Transaction declined: %s", authResp.ResponseMessage))
	}

	if err := s.repo.Update(tx); err != nil {
		return nil, fmt.Errorf("failed to update transaction record: %w", err)
	}

	return tx.ToResponse(), nil
}

func (s *transactionService) validateTransaction(req *models.TransactionRequest) error {
	if req.MerchantInfo.MerchantID == "" {
		return fmt.Errorf("merchant_id is required")
	}
	if req.MerchantInfo.MerchantName == "" {
		return fmt.Errorf("merchant_name is required")
	}
	if !s.validMerchants[req.MerchantInfo.MerchantID] {
		return fmt.Errorf("merchant %s is not verified or registered", req.MerchantInfo.MerchantID)
	}

	if req.Amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}
	if req.Amount > 1000000 {
		return fmt.Errorf("amount exceeds maximum allowed limit")
	}

	currency := strings.ToUpper(req.Currency)
	if len(currency) != 3 {
		return fmt.Errorf("currency must be a 3-letter ISO code")
	}
	if !isValidCurrencyCode(currency) {
		return fmt.Errorf("invalid currency code: %s", currency)
	}

	if err := s.validateCardInfo(&req.CardInfo); err != nil {
		return err
	}

	return nil
}

func (s *transactionService) validateCardInfo(card *models.CardInfo) error {
	if card.CardNumber == "" {
		return fmt.Errorf("card_number is required")
	}

	cleanCardNumber := removeNonDigits(card.CardNumber)
	if len(cleanCardNumber) < 13 || len(cleanCardNumber) > 19 {
		return fmt.Errorf("invalid card number length")
	}

	if !luhnCheck(cleanCardNumber) {
		return fmt.Errorf("invalid card number")
	}

	if card.ExpiryMonth == "" || card.ExpiryYear == "" {
		return fmt.Errorf("card expiry is required")
	}

	month, err := strconv.Atoi(card.ExpiryMonth)
	if err != nil || month < 1 || month > 12 {
		return fmt.Errorf("invalid expiry month")
	}

	year, err := strconv.Atoi(card.ExpiryYear)
	if err != nil || year < time.Now().Year() {
		return fmt.Errorf("invalid expiry year")
	}

	if year == time.Now().Year() && month < int(time.Now().Month()) {
		return fmt.Errorf("card has expired")
	}

	if card.CVV == "" {
		return fmt.Errorf("cvv is required")
	}
	if len(card.CVV) < 3 || len(card.CVV) > 4 {
		return fmt.Errorf("invalid cvv format")
	}

	if card.CardHolderName == "" {
		return fmt.Errorf("card_holder_name is required")
	}

	return nil
}

func (s *transactionService) updateStatus(tx *models.Transaction, newStatus models.TransactionStatus, message string) error {
	previousStatus := tx.Status
	tx.Status = newStatus
	if err := s.repo.Update(tx); err != nil {
		return err
	}
	s.logStatusChange(tx.ID, string(previousStatus), newStatus, message)
	return nil
}

func (s *transactionService) logStatusChange(transactionID string, previousStatus string, newStatus models.TransactionStatus, message string) {
	log := &models.TransactionStatusLog{
		ID:             uuid.New().String(),
		TransactionID:  transactionID,
		PreviousStatus: models.TransactionStatus(previousStatus),
		NewStatus:      newStatus,
		Message:        message,
		CreatedAt:      time.Now().UTC(),
	}
	s.repo.CreateStatusLog(log)
}

func (s *transactionService) failTransaction(tx *models.Transaction, message string, err error) (*models.TransactionResponse, error) {
	previousStatus := tx.Status
	tx.Status = models.StatusFailed
	if err != nil {
		tx.ErrorMessage = fmt.Sprintf("%s: %v", message, err)
	} else {
		tx.ErrorMessage = message
	}
	tx.ResponseMessage = message

	completedTime := time.Now().UTC()
	tx.CompletedTimestamp = &completedTime

	s.repo.Update(tx)
	s.logStatusChange(tx.ID, string(previousStatus), models.StatusFailed, tx.ErrorMessage)

	return tx.ToResponse(), fmt.Errorf(tx.ErrorMessage)
}

func (s *transactionService) GetTransaction(id string) (*models.TransactionResponse, error) {
	tx, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("transaction not found: %w", err)
	}
	return tx.ToResponse(), nil
}

func (s *transactionService) GetTransactionHistory(id string) ([]models.TransactionStatusLog, error) {
	logs, err := s.repo.FindStatusLogsByTransactionID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction history: %w", err)
	}
	return logs, nil
}

func (s *transactionService) ListTransactions(page, pageSize int) ([]models.TransactionResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	transactions, err := s.repo.FindAll(pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list transactions: %w", err)
	}

	total, err := s.repo.Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count transactions: %w", err)
	}

	responses := make([]models.TransactionResponse, len(transactions))
	for i, tx := range transactions {
		responses[i] = *tx.ToResponse()
	}

	return responses, total, nil
}

func (s *transactionService) ListTransactionsByMerchant(merchantID string, page, pageSize int) ([]models.TransactionResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	transactions, err := s.repo.FindByMerchantID(merchantID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list transactions: %w", err)
	}

	total, err := s.repo.CountByMerchantID(merchantID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count transactions: %w", err)
	}

	responses := make([]models.TransactionResponse, len(transactions))
	for i, tx := range transactions {
		responses[i] = *tx.ToResponse()
	}

	return responses, total, nil
}

func isValidCurrencyCode(code string) bool {
	validCurrencies := map[string]bool{
		"USD": true, "EUR": true, "GBP": true, "JPY": true, "CAD": true,
		"AUD": true, "CHF": true, "CNY": true, "INR": true, "MXN": true,
		"BRL": true, "KRW": true, "SGD": true, "HKD": true, "SEK": true,
		"NOK": true, "DKK": true, "NZD": true, "ZAR": true, "RUB": true,
		"TRY": true, "PLN": true, "THB": true, "IDR": true, "MYR": true,
		"PHP": true, "CZK": true, "ILS": true, "CLP": true, "AED": true,
		"SAR": true,
	}
	return validCurrencies[code]
}

func removeNonDigits(s string) string {
	var result strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			result.WriteRune(r)
		}
	}
	return result.String()
}

func luhnCheck(cardNumber string) bool {
	if !regexp.MustCompile(`^\d+$`).MatchString(cardNumber) {
		return false
	}

	var sum int
	isSecond := false

	for i := len(cardNumber) - 1; i >= 0; i-- {
		d := int(cardNumber[i] - '0')

		if isSecond {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}

		sum += d
		isSecond = !isSecond
	}

	return sum%10 == 0
}
