package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

func main() {
	port := flag.Int("port", 6284, "服务端口")
	flag.Parse()

	if envPort := os.Getenv("PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil {
			port = &p
		}
	}

	if err := InitDB(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./index.html")
		} else {
			http.NotFound(w, r)
		}
	})

	mux.HandleFunc("/api/technicians", corsHandler(TechnicianHandler))
	mux.HandleFunc("/api/technicians/", corsHandler(TechnicianHandler))
	mux.HandleFunc("/api/services", corsHandler(ServiceHandler))
	mux.HandleFunc("/api/services/", corsHandler(ServiceHandler))
	mux.HandleFunc("/api/bookings", corsHandler(BookingHandler))
	mux.HandleFunc("/api/bookings/", corsHandler(BookingHandler))
	mux.HandleFunc("/api/bookings/confirm/", corsHandler(ConfirmBookingHandler))
	mux.HandleFunc("/api/bookings/complete/", corsHandler(CompleteBookingHandler))
	mux.HandleFunc("/api/stats/monthly", corsHandler(StatsHandler))

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("服务启动成功，监听端口 %d", *port)
	log.Printf("请访问 http://localhost:%d", *port)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func corsHandler(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next(w, r)
	}
}
