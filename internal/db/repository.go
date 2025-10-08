package db

import (
	"context"
	"errors"
	"github.com/sammyklan3/zeno/internal/db/models"
	"gorm.io/gorm"
)

type merchantRepo struct {
	db *gorm.DB
}

type paymentRepo struct {
	db *gorm.DB
}

type MerchantRepository interface {
	Create(ctx context.Context, m *models.Merchant) error
	FindByAPIKey(ctx context.Context, apiKey string) (*models.Merchant, error)
	FindByEmail(ctx context.Context, email string) (*models.Merchant, error)
}

type PaymentRepository interface {
	Create(ctx context.Context, p *models.Payment) error
	UpdateStatus(ctx context.Context, txHash string, status models.PaymentStatus) error
	FindByTxHash(ctx context.Context, txHash string) (*models.Payment, error)
	ListByMerchant(ctx context.Context, merchantID string) ([]models.Payment, error)
}

type Repositories struct {
	Merchant MerchantRepository
	Payment  PaymentRepository
}

func NewRepositories(db *gorm.DB) *Repositories {
	return &Repositories{
		Merchant: &merchantRepo{db},
		Payment:  &paymentRepo{db},
	}
}

func (r *merchantRepo) Create(ctx context.Context, m *models.Merchant) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *merchantRepo) FindByAPIKey(ctx context.Context, apiKey string) (*models.Merchant, error) {
	var merchant models.Merchant
	err := r.db.WithContext(ctx).Where("api_key = ?", apiKey).First(&merchant).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &merchant, nil
}

func (r *merchantRepo) FindByEmail(ctx context.Context, email string) (*models.Merchant, error) {
	var merchant models.Merchant
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&merchant).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &merchant, nil
}

func (r *paymentRepo) Create(ctx context.Context, p *models.Payment) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *paymentRepo) UpdateStatus(ctx context.Context, txHash string, status models.PaymentStatus) error {
	result := r.db.WithContext(ctx).
		Model(&models.Payment{}).
		Where("tx_hash = ?", txHash).
		Update("status", status)
	return result.Error
}

func (r *paymentRepo) FindByTxHash(ctx context.Context, txHash string) (*models.Payment, error) {
	var payment models.Payment
	err := r.db.WithContext(ctx).Where("tx_hash = ?", txHash).First(&payment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepo) ListByMerchant(ctx context.Context, merchantID string) ([]models.Payment, error) {
	var payments []models.Payment
	err := r.db.WithContext(ctx).Where("merchant_id = ?", merchantID).Order("created_at DESC").Find(&payments).Error
	return payments, err
}