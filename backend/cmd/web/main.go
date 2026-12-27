package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"ktp-backend/internal/config"
	"ktp-backend/internal/gateway/ocr"
)

func main() {
	server := &http.Server{
		Addr:         ":" + cmp.Or(os.Getenv("PORT"), "8080"),
		Handler:      config.Bootstrap(cmp.Or(os.Getenv("OCR_URL"), "http://localhost:8000"), ocr.NewClient()),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 90 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
