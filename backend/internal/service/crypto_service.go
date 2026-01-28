package service

import (
	ccxt "github.com/ccxt/ccxt/go/v4"
	"github.com/kberktavli/crypto-aggregator/internal/models"
	"github.com/kberktavli/crypto-aggregator/internal/repository"
)

// CryptoService : Tüm borsaları yöneten ana servis
type CryptoService struct {
	exchanges map[string]ccxt.IExchange // Borsaları burada tutacagız.
	repo      *repository.CryptoRepository
}

// NewCryptoService: Servisi başlatır ve borsaları hazırlar
func NewCryptoService(repo *repository.CryptoRepository, binanceKey, binanceSecret, krakenKey, krakenSecret string) *CryptoService {
	// 1. Binance oluştur
	binanceConfig := map[string]interface{}{}
	if binanceKey != "" && binanceKey != "test-binance-key-123" {
		binanceConfig["apiKey"] = binanceKey
		binanceConfig["secret"] = binanceSecret

	}
	binanceEx := ccxt.NewBinance(binanceConfig)
	// 2. Kraken oluştur
	krakenEx := ccxt.NewKraken(map[string]interface{}{
		"apiKey": krakenKey,
		"secret": krakenSecret,
	})

	return &CryptoService{
		exchanges: map[string]ccxt.IExchange{
			"binance": binanceEx,
			"kraken":  krakenEx,
		},
		repo: repo,
	}
}

// GetPrice: Belirtilen borsadan, belirtilen coin fiyatını çeker.
func (s *CryptoService) GetPrice(exchangeName string, symbol string) (models.CryptoData, error) {
	// 1. Borsayı seç
	ex, ok := s.exchanges[exchangeName]
	if !ok {
		// Eğer borsa yoksa boş dön
		return models.CryptoData{}, nil
	}

	// 2. Piyasaları Yükle
	// Not: Performans için bu normalde "init" te bir kez yapılır ama şimdilik burada kalsin.
	if _, err := ex.LoadMarkets(); err != nil {
		return models.CryptoData{}, err
	}

	// 3. Fiyatı çek (ticker)
	ticker, err := ex.FetchTicker(symbol)
	if err != nil {
		return models.CryptoData{}, err
	}

	// 4. CCXT'nin cevabını bizim modelimize çevirme
	// Ticker yapısı içinde "Last" son fiyatı verir.
	price := 0.0
	if ticker.Last != nil {
		price = *ticker.Last
	}

	return models.CryptoData{
		Symbol:   symbol,
		Exchange: exchangeName,
		Price:    price,
	}, nil
}

func (s *CryptoService) GetAllLatestPrices() ([]models.CryptoData, error) {
	return s.repo.GetLatestPrices()
}
