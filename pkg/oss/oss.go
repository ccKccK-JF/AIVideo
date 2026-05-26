package oss

import (
	"context"
	"fmt"
	"mime/multipart"
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var client *minio.Client
var bucketName string
var publicEndpoint string

// Init 初始化 OSS 客户端
func Init() error {
	endpoint := os.Getenv("OSS_ENDPOINT")
	accessKey := os.Getenv("OSS_ACCESS_KEY")
	secretKey := os.Getenv("OSS_SECRET_KEY")
	bucketName = os.Getenv("OSS_BUCKET")
	publicEndpoint = os.Getenv("OSS_PUBLIC_ENDPOINT") // 例如: https://my-bucket.oss-cn-hangzhou.aliyuncs.com

	if endpoint == "" || accessKey == "" || secretKey == "" || bucketName == "" {
		return fmt.Errorf("OSS configuration is incomplete in environment variables")
	}

	useSSL := true
	if os.Getenv("OSS_USE_SSL") == "false" {
		useSSL = false
	}

	var err error
	client, err = minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return fmt.Errorf("failed to initialize OSS client: %w", err)
	}

	return nil
}

// UploadFile 上传文件到 OSS，返回公网可访问的 URL
func UploadFile(ctx context.Context, file *multipart.FileHeader, objectName string) (string, error) {
	if client == nil {
		return "", fmt.Errorf("OSS client is not initialized")
	}

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	_, err = client.PutObject(ctx, bucketName, objectName, src, file.Size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file to OSS: %w", err)
	}

	// 如果配置了公网访问域名，直接拼接返回
	if publicEndpoint != "" {
		return fmt.Sprintf("%s/%s", publicEndpoint, objectName), nil
	}

	// 否则默认按照 S3 格式拼接 (假设 bucket 公开可读)
	scheme := "https"
	if os.Getenv("OSS_USE_SSL") == "false" {
		scheme = "http"
	}
	endpoint := os.Getenv("OSS_ENDPOINT")
	return fmt.Sprintf("%s://%s.%s/%s", scheme, bucketName, endpoint, objectName), nil
}
