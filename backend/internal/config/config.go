package config

import (
	"fmt"

	"github.com/hashicorp/vault/api"
)

// Uygulamanın tüm ihtiyaç duyduğu tüm ayarları (DB şifresi, API keyler) tutacak bir çatı oluşturuyoruz.
type Config struct {
	BinanceAPIKey    string
	BinanceSecretKey string
	KrakenAPIKey     string
	KrakenSecretKey  string
	PostgresDSN      string // Veritabanı bağlantı adresi DSN-> Data Source Name demekmiş, yani connection string.
}

// LoadConfig: Vault'a bağlanır ve ayarları çeker.
func LoadConfig() (*Config, error) {
	// 1. Vault istemcisi oluştur (config değişkeni, vault istemcisinin ayarlarıdır)
	config := api.DefaultConfig()

	// Docker localde çalıştığı için adresimiz:
	config.Address = "http://localhost:8200"

	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("vault client oluşturulamadı: %w", err)
	}

	// 2. Token Ayarla (Dev modunda 'root' demiştik.)
	// Normalde bunu os.Getenv ("VAULT_TOKEN") ile alırız.
	client.SetToken("root")

	// 3. Sırrı oku
	secret, err := client.Logical().Read("secret/data/crypto-app")
	if err != nil {
		return nil, fmt.Errorf("vault'tan veri okunamadı: %w", err)
	}
	if secret == nil {
		return nil, fmt.Errorf("belirtilen yolda secret bulunamadı (path yanlıs olabilir.)")
	}

	// 4. Gelen veriyi çözümle (Parsing işlemi)
	// Vault v2 cevabı şöyledir: {"data": {"data": {"BINANCE_API_KEY": "...."}}}
	// Bu yüzden iki kere "data" anahtarına girmemiz lazım.
	data, ok := secret.Data["data"].(map[string]interface{}) //map[key]value
	if !ok {
		return nil, fmt.Errorf("veri formatı hatalı")
	}

	// 5. Config nesnesini doldur
	cfg := &Config{
		// Map'ten gelen veri 'interface{}' oldugu için string'e çeviriyoruz - type assertion yapıyoruz yani
		BinanceAPIKey:    getStr(data, "BINANCE_API_KEY"),
		BinanceSecretKey: getStr(data, "BINANCE_SECRET_KEY"),
		KrakenAPIKey:     getStr(data, "KRAKEN_API_KEY"),
		KrakenSecretKey:  getStr(data, "KRAKEN_SECRET_KEY"),

		// Veritabanı adresi (Şimdilik hardcode yapıyoruz, sonra bunu da Vault'a koyabiliriz.)
		// Format: postgres://user:password@localhost:5432/dbname?sslmode=disable
		PostgresDSN: "postgres://user:password@localhost:5432/crypto_db?sslmode=disable",
	}
	return cfg, nil
}

func getStr(m map[string]interface{}, key string) string {
	val, ok := m[key]
	if !ok {
		return ""
	}
	s, ok := val.(string)
	if !ok {
		return ""
	}
	return s
}
