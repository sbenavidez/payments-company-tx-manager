package repository

import (
	"github.com/payments-company/tx-manager/internal/models"
	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(transaction *models.Transaction) error
	Update(transaction *models.Transaction) error
	FindByID(id string) (*models.Transaction, error)
	FindByMerchantID(merchantID string, limit, offset int) ([]models.Transaction, error)
	FindByStatus(status models.TransactionStatus, limit, offset int) ([]models.Transaction, error)
	FindAll(limit, offset int) ([]models.Transaction, error)
	Count() (int64, error)
	CountByMerchantID(merchantID string) (int64, error)
	CreateStatusLog(log *models.TransactionStatusLog) error
	FindStatusLogsByTransactionID(transactionID string) ([]models.TransactionStatusLog, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(transaction *models.Transaction) error {
	return r.db.Create(transaction).Error
}

func (r *transactionRepository) Update(transaction *models.Transaction) error {
	return r.db.Save(transaction).Error
}

func (r *transactionRepository) FindByID(id string) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.Where("id = ?", id).First(&transaction).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *transactionRepository) FindByMerchantID(merchantID string, limit, offset int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.Where("merchant_id = ?", merchantID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&transactions).Error
	return transactions, err
}

func (r *transactionRepository) FindByStatus(status models.TransactionStatus, limit, offset int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.Where("status = ?", status).Order("created_at DESC").Limit(limit).Offset(offset).Find(&transactions).Error
	return transactions, err
}

func (r *transactionRepository) FindAll(limit, offset int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&transactions).Error
	return transactions, err
}

func (r *transactionRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.Transaction{}).Count(&count).Error
	return count, err
}

func (r *transactionRepository) CountByMerchantID(merchantID string) (int64, error) {
	var count int64
	err := r.db.Model(&models.Transaction{}).Where("merchant_id = ?", merchantID).Count(&count).Error
	return count, err
}

func (r *transactionRepository) CreateStatusLog(log *models.TransactionStatusLog) error {
	return r.db.Create(log).Error
}

func (r *transactionRepository) FindStatusLogsByTransactionID(transactionID string) ([]models.TransactionStatusLog, error) {
	var logs []models.TransactionStatusLog
	err := r.db.Where("transaction_id = ?", transactionID).Order("created_at ASC").Find(&logs).Error
	return logs, err
}
