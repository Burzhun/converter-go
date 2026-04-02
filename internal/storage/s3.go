package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"converter-go-mux/pkg/utils"
)

type S3Storage struct {
	client     *s3.Client
	bucketName string
}

func NewS3(accessKey, secretKey, region, bucketName, endpoint string) *S3Storage {
	cfg := aws.Config{
		Region:      region,
		Credentials: credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})
	return &S3Storage{client: client, bucketName: bucketName}
}

func (s *S3Storage) Get(id string) ([]byte, error) {
	resp, err := s.client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(id),
	})
	if err != nil {
		return nil, fmt.Errorf("s3 GetObject error: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("s3 read body error: %w", err)
	}
	return data, nil
}

func (s *S3Storage) Upload(data []byte, filename, mimeType string) (string, error) {
	id := utils.NewUUID()
	formattedName := utils.FormatFileName(filename)
	encodedName := url.PathEscape(formattedName)

	_, err := s.client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:      aws.String(s.bucketName),
		Key:         aws.String(id),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(mimeType),
		Metadata:    map[string]string{"originalName": encodedName},
	})
	if err != nil {
		return "", fmt.Errorf("s3 PutObject error: %w", err)
	}
	return id, nil
}
