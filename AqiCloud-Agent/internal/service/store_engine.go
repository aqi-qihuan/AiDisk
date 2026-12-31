package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aqi/AqiCloud-Agent/internal/config"
	"github.com/aqi/AqiCloud-Agent/internal/model"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

var (
	storeEngine     *StoreEngine
	storeEngineOnce sync.Once
)

func getStoreEngine() *StoreEngine {
	storeEngineOnce.Do(func() {
		storeEngine = NewStoreEngine()
	})
	return storeEngine
}

type StoreEngine struct {
	client             *s3.Client
	bucket             string
	avatarBucket       string
	presignClient      *s3.PresignClient
	externalPresign    *s3.PresignClient
	externalPathPrefix string
}

func NewStoreEngine() *StoreEngine {
	cfg := config.GetConfig()
	creds := credentials.NewStaticCredentialsProvider(cfg.MinIOAccessKeyID, cfg.MinIOSecretAccessKey, "")

	// 内部端点用于后端与 MinIO 通信
	internalEndpoint := "http://" + cfg.MinIOEndpoint
	awsCfg := aws.Config{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(internalEndpoint),
		Credentials:  creds,
	}
	// 强制使用 path-style 访问，避免 virtual-hosted-style 导致的 DNS 解析问题
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})
	presignClient := s3.NewPresignClient(client)

	engine := &StoreEngine{
		client:        client,
		bucket:        cfg.MinIOBucketName,
		avatarBucket:  cfg.MinIOAvatarBucket,
		presignClient: presignClient,
	}
	// 外部预签名：使用公网端点签名（Host/Path 与被 Nginx 改写后的上游请求一致），
	// 再在 URL 路径前补回代理前缀（如 /minio），避免仅替换域名导致 SignatureDoesNotMatch。
	if cfg.MinIOExternalEndpoint != "" {
		if u, err := url.Parse(cfg.MinIOExternalEndpoint); err == nil && u.Scheme != "" && u.Host != "" {
			extCfg := awsCfg
			extCfg.BaseEndpoint = aws.String(u.Scheme + "://" + u.Host)
			extClient := s3.NewFromConfig(extCfg, func(o *s3.Options) {
				o.UsePathStyle = true
			})
			engine.externalPresign = s3.NewPresignClient(extClient)
			engine.externalPathPrefix = strings.TrimRight(u.Path, "/")
		}
	}
	return engine
}

func (e *StoreEngine) outputPresignClient() *s3.PresignClient {
	if e.externalPresign != nil {
		return e.externalPresign
	}
	return e.presignClient
}

// externalizeURL 在外部预签名 URL 路径前补回代理前缀（签名针对的是去掉前缀后的规范路径）
func (e *StoreEngine) externalizeURL(raw string) string {
	if e.externalPresign == nil || e.externalPathPrefix == "" {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.Path = e.externalPathPrefix + u.Path
	return u.String()
}

func (e *StoreEngine) Upload(ctx context.Context, reader io.Reader, objectKey string, size int64) error {
	_, err := e.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(e.bucket),
		Key:           aws.String(objectKey),
		Body:          reader,
		ContentLength: aws.Int64(size),
	})
	return err
}

func (e *StoreEngine) UploadAvatar(ctx context.Context, reader io.Reader, filename string) (string, error) {
	ext := filepath.Ext(filename)
	now := time.Now()
	key := fmt.Sprintf("%d/%d/%d/%s%s", now.Year(), now.Month(), now.Day(),
		fmt.Sprintf("%d", time.Now().UnixNano()), ext)

	_, err := e.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(e.avatarBucket),
		Key:    aws.String(key),
		Body:   reader,
	})
	if err != nil {
		return "", err
	}

	cfg := config.GetConfig()
	// 使用外部端点生成 URL（通过 Nginx 代理）
	externalEndpoint := cfg.MinIOExternalEndpoint
	if externalEndpoint == "" {
		externalEndpoint = "http://" + cfg.MinIOEndpoint
	}
	return fmt.Sprintf("%s/%s/%s", externalEndpoint, e.avatarBucket, key), nil
}

func (e *StoreEngine) Download(ctx context.Context, objectKey string) (io.ReadCloser, int64, error) {
	resp, err := e.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(e.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return nil, 0, err
	}
	size := int64(0)
	if resp.ContentLength != nil {
		size = *resp.ContentLength
	}
	return resp.Body, size, nil
}

func (e *StoreEngine) Delete(ctx context.Context, objectKey string) error {
	_, err := e.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(e.bucket),
		Key:    aws.String(objectKey),
	})
	return err
}

func (e *StoreEngine) GeneratePresignedGetURL(ctx context.Context, objectKey string, expires time.Duration) (string, error) {
	req, err := e.outputPresignClient().PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(e.bucket),
		Key:    aws.String(objectKey),
	}, func(o *s3.PresignOptions) {
		o.Expires = expires
	})
	if err != nil {
		return "", err
	}
	return e.externalizeURL(req.URL), nil
}

func (e *StoreEngine) GeneratePresignedPutURL(ctx context.Context, objectKey string, expires time.Duration) (string, error) {
	req, err := e.outputPresignClient().PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(e.bucket),
		Key:    aws.String(objectKey),
	}, func(o *s3.PresignOptions) {
		o.Expires = expires
	})
	if err != nil {
		return "", err
	}
	return e.externalizeURL(req.URL), nil
}

func (e *StoreEngine) PresignUploadPart(ctx context.Context, objectKey, uploadID string, partNumber int32, expires time.Duration) (string, error) {
	req, err := e.outputPresignClient().PresignUploadPart(ctx, &s3.UploadPartInput{
		Bucket:     aws.String(e.bucket),
		Key:        aws.String(objectKey),
		UploadId:   aws.String(uploadID),
		PartNumber: aws.Int32(partNumber),
	}, func(o *s3.PresignOptions) {
		o.Expires = expires
	})
	if err != nil {
		return "", err
	}
	return e.externalizeURL(req.URL), nil
}

func (e *StoreEngine) CreateMultipartUpload(ctx context.Context, objectKey string) (string, error) {
	resp, err := e.client.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{
		Bucket: aws.String(e.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(resp.UploadId), nil
}

func (e *StoreEngine) CompleteMultipartUpload(ctx context.Context, objectKey, uploadID string, parts []types.CompletedPart) error {
	_, err := e.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(e.bucket),
		Key:      aws.String(objectKey),
		UploadId: aws.String(uploadID),
		MultipartUpload: &types.CompletedMultipartUpload{
			Parts: parts,
		},
	})
	return err
}

func (e *StoreEngine) ListMultipartParts(ctx context.Context, objectKey, uploadID string) ([]model.PartSummary, error) {
	resp, err := e.client.ListParts(ctx, &s3.ListPartsInput{
		Bucket:   aws.String(e.bucket),
		Key:      aws.String(objectKey),
		UploadId: aws.String(uploadID),
	})
	if err != nil {
		return nil, err
	}
	parts := make([]model.PartSummary, 0, len(resp.Parts))
	for _, p := range resp.Parts {
		lm := ""
		if p.LastModified != nil {
			lm = p.LastModified.Format("2006-01-02 15:04:05")
		}
		parts = append(parts, model.PartSummary{
			PartNumber:   int(*p.PartNumber),
			ETag:         aws.ToString(p.ETag),
			Size:         *p.Size,
			LastModified: lm,
		})
	}
	return parts, nil
}

func (e *StoreEngine) GetBucket() string       { return e.bucket }
func (e *StoreEngine) GetAvatarBucket() string { return e.avatarBucket }

func (e *StoreEngine) DoesObjectExist(ctx context.Context, objectKey string) (bool, error) {
	_, err := e.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(e.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		if _, ok := errors.AsType[*types.NotFound](err); ok {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
