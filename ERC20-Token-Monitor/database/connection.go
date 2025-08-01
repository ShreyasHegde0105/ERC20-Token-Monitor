package database

import (
	"erc20-token-monitor/models"
	"fmt"
	"math/big"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Database struct {
	DB *gorm.DB
}

func NewConnection(host, user, password, dbname string, port int) (*Database, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC",
		host, user, password, dbname, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	return &Database{DB: db}, nil
}

func (d *Database) AutoMigrate() error {
	return d.DB.AutoMigrate(
		&models.TokenTransaction{},
		&models.Token{},
		&models.WalletBalance{},
	)
}

func (d *Database) SaveTransaction(tx *models.TokenTransaction) error {
	result := d.DB.Create(tx)
	if result.Error != nil {
		// Handle duplicate entries gracefully
		if result.Error.Error() == "duplicate key value violates unique constraint" {
			return nil // Already exists, skip
		}
		return result.Error
	}
	return nil
}

func (d *Database) SaveTransactions(txs []models.TokenTransaction) error {
	// Use batch insert for better performance
	result := d.DB.CreateInBatches(txs, 100)
	return result.Error
}

// New methods for API functionality

func (d *Database) GetTransactions(limit, offset int) ([]models.TokenTransaction, error) {
	var transactions []models.TokenTransaction
	result := d.DB.Order("created_at desc").Limit(limit).Offset(offset).Find(&transactions)
	return transactions, result.Error
}

func (d *Database) GetTransactionsByToken(tokenAddress string, limit, offset int) ([]models.TokenTransaction, error) {
	var transactions []models.TokenTransaction
	result := d.DB.Where("token_address = ?", tokenAddress).
		Order("created_at desc").
		Limit(limit).
		Offset(offset).
		Find(&transactions)
	return transactions, result.Error
}

func (d *Database) GetTotalTransactionCount() (int64, error) {
	var count int64
	result := d.DB.Model(&models.TokenTransaction{}).Count(&count)
	return count, result.Error
}

func (d *Database) GetTransactionCountByToken(tokenAddress string) (int64, error) {
	var count int64
	result := d.DB.Model(&models.TokenTransaction{}).Where("token_address = ?", tokenAddress).Count(&count)
	return count, result.Error
}

func (d *Database) GetTransactionsByWallet(walletAddress string, limit, offset int) ([]models.TokenTransaction, error) {
	var transactions []models.TokenTransaction
	result := d.DB.Where("from_address = ? OR to_address = ?", walletAddress, walletAddress).
		Order("created_at desc").
		Limit(limit).
		Offset(offset).
		Find(&transactions)
	return transactions, result.Error
}

func (d *Database) GetTransactionCountByWallet(walletAddress string) (int64, error) {
	var count int64
	result := d.DB.Model(&models.TokenTransaction{}).
		Where("from_address = ? OR to_address = ?", walletAddress, walletAddress).
		Count(&count)
	return count, result.Error
}

func (d *Database) GetWalletBalance(walletAddress, tokenAddress string) (string, error) {
	var transactions []models.TokenTransaction

	err := d.DB.Where("token_address = ? AND (from_address = ? OR to_address = ?)", tokenAddress, walletAddress, walletAddress).Find(&transactions).Error
	if err != nil {
		return "0", err
	}

	balance := big.NewInt(0)

	for _, tx := range transactions {
		value, ok := new(big.Int).SetString(tx.Value, 10)
		if !ok {
			continue
		}
		if tx.ToAddress == walletAddress {
			balance.Add(balance, value)
		} else if tx.FromAddress == walletAddress {
			balance.Sub(balance, value)
		}
	}

	return balance.String(), nil
}
