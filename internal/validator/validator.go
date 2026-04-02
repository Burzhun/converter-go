package validator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
)

type Validator struct {
	baseURL string
	client  *http.Client
}

func New(baseURL string) *Validator {
	return &Validator{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 0},
	}
}

type validationResponse struct {
	Report struct {
		BatchSummary struct {
			ValidationSummary struct {
				CompliantPdfaCount int `json:"compliantPdfaCount"`
			} `json:"validationSummary"`
		} `json:"batchSummary"`
	} `json:"report"`
}

func (v *Validator) Validate(id string, data []byte) (bool, error) {
	log.Printf("validating %s.pdf", id)

	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	part, err := w.CreateFormFile("file", id+".pdf")
	if err != nil {
		return false, fmt.Errorf("create form file error: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return false, fmt.Errorf("write form file error: %w", err)
	}
	w.Close()

	req, err := http.NewRequest(http.MethodPost, v.baseURL+"/api/validate/1a", &body)
	if err != nil {
		return false, fmt.Errorf("create request error: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Accept", "application/json")

	resp, err := v.client.Do(req)
	if err != nil {
		log.Printf("%s.pdf validation failed: %v", id, err)
		return false, nil
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("%s.pdf read response error: %v", id, err)
		return false, nil
	}

	var result validationResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		log.Printf("%s.pdf unmarshal response error: %v", id, err)
		return false, nil
	}

	valid := result.Report.BatchSummary.ValidationSummary.CompliantPdfaCount == 1
	if valid {
		log.Printf("%s.pdf validation passed", id)
	} else {
		log.Printf("%s.pdf validation failed", id)
	}
	return valid, nil
}
