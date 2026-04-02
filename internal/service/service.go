package service

import (
	"encoding/base64"
	"fmt"
	"log"

	"converter-go-mux/pkg/utils"
)

// Converter converts raw file bytes to PDF/A.
type Converter interface {
	Convert(id string, data []byte) ([]byte, error)
}

// Validator validates that a PDF is PDF/A-1a compliant.
type Validator interface {
	Validate(id string, data []byte) (bool, error)
}

// Storage handles file persistence.
type Storage interface {
	Get(id string) ([]byte, error)
	Upload(data []byte, filename, mimeType string) (string, error)
}

// Request / response DTOs

type ConvertFromS3Request struct {
	FileID   string `json:"fileId"`
	Filename string `json:"filename"`
}

type ConvertFromBase64Request struct {
	Base64 string `json:"base64"`
}

type ConvertFromS3Response struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Size     int    `json:"size"`
}

type ConvertFromBase64Response struct {
	Base64 string `json:"base64"`
}

// Service orchestrates conversion, validation and storage.
type Service struct {
	converter Converter
	validator Validator
	storage   Storage
}

func New(converter Converter, validator Validator, storage Storage) *Service {
	return &Service{
		converter: converter,
		validator: validator,
		storage:   storage,
	}
}

func (s *Service) ConvertFromBase64(b64 string) (*ConvertFromBase64Response, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("base64 decode error: %w", err)
	}

	id := utils.NewUUID()

	converted, err := s.converter.Convert(id, raw)
	if err != nil {
		log.Printf("conversion error [%s]: %v", id, err)
		return nil, err
	}

	valid, err := s.validator.Validate(id, converted)
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, fmt.Errorf("%s.pdf validation failed", id)
	}

	return &ConvertFromBase64Response{
		Base64: base64.StdEncoding.EncodeToString(converted),
	}, nil
}

func (s *Service) ConvertFromS3(fileID, filename string) (*ConvertFromS3Response, error) {
	data, err := s.storage.Get(fileID)
	if err != nil {
		return nil, fmt.Errorf("s3 get error: %w", err)
	}

	converted, err := s.converter.Convert(fileID, data)
	if err != nil {
		log.Printf("conversion error [%s]: %v", fileID, err)
		return nil, err
	}

	valid, err := s.validator.Validate(fileID, converted)
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, fmt.Errorf("%s.pdf validation failed", fileID)
	}

	newFilename := utils.ReplaceExtension(filename, "pdf")

	uploadedID, err := s.storage.Upload(converted, newFilename, "application/pdf")
	if err != nil {
		return nil, fmt.Errorf("s3 upload error: %w", err)
	}

	return &ConvertFromS3Response{
		ID:       uploadedID,
		Filename: newFilename,
		Size:     len(converted),
	}, nil
}
