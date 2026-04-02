package main

import (
	"log"
	"net/http"
	"os/exec"
	"time"

	"github.com/gorilla/mux"

	"converter-go-mux/internal/config"
	"converter-go-mux/internal/converter"
	"converter-go-mux/internal/handler"
	"converter-go-mux/internal/service"
	"converter-go-mux/internal/storage"
	"converter-go-mux/internal/validator"
)

func main() {
	if out, err := exec.Command("soffice", "--version").CombinedOutput(); err != nil {
		log.Printf("soffice check error: %v", err)
	} else {
		log.Printf("soffice version: %s", string(out))
	}

	cfg := config.Load()

	conv := converter.New()
	val := validator.New(cfg.PdfaValidatorBaseURL)
	stor := storage.NewS3(cfg.S3AccessKey, cfg.S3SecretKey, cfg.S3Region, cfg.S3BucketName, cfg.S3Endpoint)
	svc := service.New(conv, val, stor)
	h := handler.New(svc)

	r := mux.NewRouter()
	r.Use(loggingMiddleware)
	r.Use(jsonMiddleware)

	r.HandleFunc("/health", h.Health).Methods(http.MethodGet)
	r.HandleFunc("/api/convert/s3", h.ConvertFromS3).Methods(http.MethodPost)
	r.HandleFunc("/api/convert/base64", h.ConvertFromBase64).Methods(http.MethodPost)

	srv := &http.Server{
		Addr:        "0.0.0.0:" + cfg.Port,
		Handler:     r,
		IdleTimeout: 120 * time.Second,
	}

	log.Printf("HTTP server starting on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.RequestURI, time.Since(start))
	})
}

func jsonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}
