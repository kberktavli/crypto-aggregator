package repository

import (
	"database/sql"
	"fmt"

	"github.com/kberktavli/crypto-aggregator/internal/models"
)

// Veritabanı işlemleri yapan yapıdır. (depo sorumlusu)
type CryptoRepository struct {
	db *sql.DB
}

// NewCryptoRepository : yeni bir depo sorumlusu oluşturur.
func NewCryptoRepository(db *sql.DB) *CryptoRepository {
	return &CryptoRepository{
		db: db,
	}
}

func (r *CryptoRepository) Save(data models.CryptoData) error {
	query := `
		INSERT INTO crypto_data (symbol, exchange,price, timestamp)
		VALUES ($1,$2,$3,$4)
		RETURNING id
	`
	// QueryRow kullanarak ekleme yapıyoruz ve olusan ID'yi geri alıyoruz.
	err := r.db.QueryRow(query, data.Symbol, data.Exchange, data.Price, data.TimeStamp).Scan(&data.ID)
	if err != nil {
		return fmt.Errorf("veri kaydedilemedi: %w", err)
	}
	return nil
}

func (r *CryptoRepository) GetLatestPrices() ([]models.CryptoData, error) {
	// Bu sql sorgusu, sembollere göre grupla ve her grubun en son tarihli kaydını getir demektir.
	query := `
		SELECT DISTINCT ON (symbol) id, symbol, exchange, price, timestamp
		FROM crypto_data
		ORDER BY symbol, timestamp DESC;
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("veri okunamadı: %w", err)
	}
	defer rows.Close()
	var result []models.CryptoData
	for rows.Next() {
		var c models.CryptoData
		// veriyi okuyup struct'a dolduruyoruz
		if err := rows.Scan(&c.ID, &c.Symbol, &c.Exchange, &c.Price, &c.TimeStamp); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, nil
}
