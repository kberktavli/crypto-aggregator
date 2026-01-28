package grpc

import (
	"context"
	"fmt"

	"github.com/kberktavli/crypto-aggregator/internal/repository"
	pb "github.com/kberktavli/crypto-aggregator/proto"
)

// CryptoHandler: Bizim gRPC sunucumuzun beyni
// protoc'un ürettiği UnimplementedCryptoServiceServer'i miras almalı
type CryptoHandler struct {
	pb.UnimplementedCryptoServiceServer
	repo *repository.CryptoRepository
}

func NewCryptoHandler(repo *repository.CryptoRepository) *CryptoHandler {
	return &CryptoHandler{repo: repo}
}

// GetLatestPrices: Proto dosyasında tanımladığımız fonksiyonun gerçek hali.
func (h *CryptoHandler) GetLatestPrices(ctx context.Context, req *pb.PriceRequest) (*pb.PriceResponse, error) {
	fmt.Println("🔔 gRPC İsteği Geldi: Fiyatlar Soruluyor...")

	// 1. Veritabanından en son fiyatları çek
	data, err := h.repo.GetLatestPrices()
	if err != nil {
		return nil, err
	}

	// 2. Veriyi Proto formatına dönüştür
	// Bizim modelimiz ile proto modeli farklıdır. çeviri yapmalıyız
	var protoList []*pb.CryptoData
	for _, d := range data {
		//Eğer kullanıcı belirli coinleri istediyse filtrele
		if len(req.Symbols) > 0 && !contains(req.Symbols, d.Symbol) {
			continue
		}
		protoList = append(protoList, &pb.CryptoData{
			Symbol:    d.Symbol,
			Exchange:  d.Exchange,
			Price:     d.Price,
			Timestamp: d.TimeStamp.Format("2026-01-02 15:04:05"),
		})
	}

	// 3. Cevabı döndür
	return &pb.PriceResponse{Data: protoList}, nil
}

// Yardımcı fonksiyon: liste içinde eleman var mı ?
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
