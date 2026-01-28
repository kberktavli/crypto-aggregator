"use client";

import { useEffect, useState } from "react";
import axios from "axios";
import { RefreshCcw } from "lucide-react";

// Veri Modeli
interface CryptoData {
  symbol: string;
  exchange: string;
  price: number;
  timestamp: string;
}

export default function Home() {
  const [data, setData] = useState<CryptoData[]>([]);
  const [loading, setLoading] = useState(true);
  const [lastUpdated, setLastUpdated] = useState<string>("");

  useEffect(() => {
    // 1. Fonksiyonu useEffect'in içine tanımlıyoruz (React Best Practice)
    const fetchData = async () => {
      try {
        const res = await axios.get("http://localhost:8080/api/prices");
        
        // Veriyi state'e atıyoruz
        setData(res.data);
        setLastUpdated(new Date().toLocaleTimeString());
        setLoading(false);
      } catch (error) {
        console.error("Veri çekme hatası:", error);
        setLoading(false);
      }
    };

    // 2. İlk açılışta hemen çalıştır
    fetchData();

    // 3. Her 5 saniyede bir tekrarla
    const interval = setInterval(() => {
      fetchData();
    }, 5000);

    // 4. Sayfadan çıkınca sayacı durdur (Temizlik)
    return () => clearInterval(interval);
  }, []);

  return (
    <main className="min-h-screen bg-slate-950 text-slate-200 p-8">
      {/* Header Alanı */}
      <header className="flex justify-between items-center mb-10 border-b border-slate-800 pb-4">
        <div>
          <h1 className="text-3xl font-bold bg-gradient-to-r from-blue-400 to-emerald-400 text-transparent bg-clip-text">
            Crypto Aggregator
          </h1>
          <p className="text-slate-400 text-sm mt-1">
            Backend: Go (gRPC) • Frontend: Next.js
          </p>
        </div>
        <div className="flex items-center gap-2 px-3 py-1 bg-emerald-500/10 text-emerald-400 rounded-full text-xs font-medium border border-emerald-500/20">
          <div className="w-2 h-2 bg-emerald-500 rounded-full animate-pulse" />
          Sistem Online
        </div>
      </header>

      {/* Tablo Alanı */}
      <div className="max-w-4xl mx-auto bg-slate-900 border border-slate-800 rounded-xl overflow-hidden shadow-2xl">
        <div className="p-4 bg-slate-800/50 border-b border-slate-800 flex justify-between items-center">
          <div className="flex items-center gap-2">
            <h2 className="font-semibold text-slate-100">Canlı Piyasa</h2>
            <span className="text-xs text-slate-500">
              (Son Güncelleme: {lastUpdated})
            </span>
          </div>
          {/* Manuel Yenileme Butonu (Görsellik için, zaten otomatik yenileniyor) */}
          <button 
            className="p-2 hover:bg-slate-700 rounded-lg transition-colors active:scale-95"
          >
            <RefreshCcw size={18} className={`text-slate-400 ${loading ? "animate-spin" : ""}`} />
          </button>
        </div>

        {/* Yükleniyor veya Tablo Gösterimi */}
        {loading && data.length === 0 ? (
          <div className="p-10 text-center text-slate-500 animate-pulse">
            <a>Veriler Backend`den Çekiliyor...</a>
          </div>
        ) : (
          <table className="w-full text-left">
            <thead className="bg-slate-950/50 text-slate-400 text-sm uppercase font-medium">
              <tr>
                <th className="px-6 py-4">Sembol</th>
                <th className="px-6 py-4">Borsa</th>
                <th className="px-6 py-4 text-right">Fiyat (USDT)</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {data.map((coin, index) => (
                <tr key={index} className="hover:bg-slate-800/50 transition-colors group">
                  <td className="px-6 py-4 font-medium text-slate-200 flex items-center gap-2">
                    {/* Coin Logosu (Basit yuvarlak) */}
                    <div className={`w-8 h-8 rounded-full flex items-center justify-center text-xs font-bold ${
                        coin.symbol.includes("BTC") ? "bg-orange-500/20 text-orange-500" :
                        coin.symbol.includes("ETH") ? "bg-blue-500/20 text-blue-500" :
                        "bg-slate-700 text-slate-300"
                    }`}>
                      {coin.symbol.substring(0, 1)}
                    </div>
                    {coin.symbol}
                  </td>
                  <td className="px-6 py-4">
                    {/* Borsa Etiketi */}
                    <span className={`px-2 py-1 rounded text-xs font-medium border uppercase ${
                      coin.exchange === 'binance' 
                        ? 'bg-yellow-500/10 text-yellow-500 border-yellow-500/20' 
                        : 'bg-purple-500/10 text-purple-500 border-purple-500/20'
                    }`}>
                      {coin.exchange}
                    </span>
                  </td>
                  <td className="px-6 py-4 text-right font-mono text-lg tracking-tight">
                    ${coin.price?.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 4 })}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </main>
  );
}