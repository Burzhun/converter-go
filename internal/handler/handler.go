package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"converter-go-mux/internal/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"status":"ok"}`)
}

func (h *Handler) ConvertFromS3(w http.ResponseWriter, r *http.Request) {
	var req service.ConvertFromS3Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.FileID == "" || req.Filename == "" {
		writeError(w, "fileId and filename are required", http.StatusBadRequest)
		return
	}

	result, err := h.svc.ConvertFromS3(req.FileID, req.Filename)
	if err != nil {
		log.Printf("conversion failed: %v", err)
		writeError(w, "conversion failed", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("encode response error: %v", err)
	}
}

func (h *Handler) ConvertFromBase64(w http.ResponseWriter, r *http.Request) {
	var req service.ConvertFromBase64Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Base64 == "" {
		writeError(w, "base64 is required", http.StatusBadRequest)
		return
	}

	result, err := h.svc.ConvertFromBase64(req.Base64)
	if err != nil {
		log.Printf("base64 conversion failed: %v", err)
		writeError(w, "conversion failed", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("encode response error: %v", err)
	}
}

func writeError(w http.ResponseWriter, msg string, code int) {
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"error":"%s"}`, msg)
}
