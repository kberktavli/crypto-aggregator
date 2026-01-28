package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/kberktavli/crypto-aggregator/internal/config"
	grpcHandler "github.com/kberktavli/crypto-aggregator/internal/delivery/grpc"
	"github.com/kberktavli/crypto-aggregator/internal/delivery/http"
	"github.com/kberktavli/crypto-aggregator/internal/repository"
	"github.com/kberktavli/crypto-aggregator/internal/service"
	pb "github.com/kberktavli/crypto-aggregator/proto"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
)

func main() {
	fmt.Println("🚀 Crypto Aggregator Başlatılıyor...")

	// 1. Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Config Hatası: %v", err)
	}

	// 2. DB
	db, err := sql.Open("postgres", cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("DB Hatası: %v", err)
	}
	defer db.Close()
	repo := repository.NewCryptoRepository(db)

	// 3. Service (Artık Repo'yu da alıyor)
	cryptoService := service.NewCryptoService(
		repo, // <--- YENİ PARAMETRE
		cfg.BinanceAPIKey, cfg.BinanceSecretKey,
		cfg.KrakenAPIKey, cfg.KrakenSecretKey,
	)

	// 4. Arka Plan Veri Çekme Botu (Service'i direkt veriyoruz)
	go startBackgroundDataFetcher(cryptoService, repo)

	// 5. gRPC Sunucusu (50051)
	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("gRPC Port hatası: %v", err)
		}

		s := grpc.NewServer()
		// gRPC Handler hala eski usul çalışıyor (Repo ile)
		// İstenirse burası da Service üzerinden yapılabilir ama şimdilik kalsın.
		pb.RegisterCryptoServiceServer(s, grpcHandler.NewCryptoHandler(repo))

		fmt.Println("✅ gRPC Sunucusu 50051 portunda aktif.")
		if err := s.Serve(lis); err != nil {
			log.Fatalf("gRPC Sunucu hatası: %v", err)
		}
	}()

	// 6. GoFiber Sunucusu (3000)
	app := fiber.New()
	app.Use(cors.New()) // Frontend erişimi için izin

	// HTTP Handler'ı kur ve rotaları ekle
	h := http.NewCryptoHandler(cryptoService)
	h.RegisterRoutes(app)

	fmt.Println("🌍 HTTP (GoFiber) Sunucusu 3000 portunda aktif.")
	log.Fatal(app.Listen(":8080")) // Ana thread burada bekler
}

// Yardımcı Fonksiyon
func startBackgroundDataFetcher(svc *service.CryptoService, repo *repository.CryptoRepository) {
	// Artık svc'yi tekrar oluşturmuyoruz, main'den geleni kullanıyoruz.

	binanceSymbols := []string{
		"BTC/USDT", "ETH/USDT", "BNB/USDT", "SOL/USDT", "XRP/USDT",
		"DOGE/USDT", "ADA/USDT", "AVAX/USDT", "DOT/USDT", "MATIC/USDT",
	}
	krakenSymbols := []string{
		"LTC/USDT", "UNI/USDT", "LINK/USDT", "ATOM/USDT", "XLM/USDT",
		"BCH/USDT", "ALGO/USDT", "VET/USDT", "ICP/USDT", "FIL/USDT",
	}
	for {
		fmt.Println("🔄 Arka plan: Veriler güncelleniyor...")
		processExchange(svc, repo, "binance", binanceSymbols)
		processExchange(svc, repo, "kraken", krakenSymbols)

		fmt.Println("zzz... 1 dakika uyku.")
		time.Sleep(1 * time.Minute)
	}
}

func processExchange(svc *service.CryptoService, repo *repository.CryptoRepository, exchangeName string, symbols []string) {
	for _, symbol := range symbols {
		data, err := svc.GetPrice(exchangeName, symbol)
		if err != nil {
			log.Printf("❌ %s Hatası: %v", exchangeName, err)
			continue
		}
		_ = repo.Save(data)
		time.Sleep(200 * time.Millisecond)
	}
}
