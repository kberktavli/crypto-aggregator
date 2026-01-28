package models

import "time"

// CryptoData: Veritabanındaki "crypto_data" tablosunun ikiz kardeşidir.
type CryptoData struct {
	ID        int       `json:"id"`
	Symbol    string    `json:"symbol"`
	Exchange  string    `json:"exchange"`
	Price     float64   `json:"price"`
	TimeStamp time.Time `json:"timestamp"`
}
