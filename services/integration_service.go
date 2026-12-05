package services

import (
    "context"
    "fmt"
    "io"
    "log/slog"
    "os"
    "time"

    "github.com/minio/minio-go/v7"
    "github.com/minio/minio-go/v7/pkg/credentials"
)

type IntegrationService struct {
    client *minio.Client
    bucket string
}

func NewIntegrationService() (*IntegrationService, error) {
    endpoint := envOr("MINIO_ENDPOINT", "localhost:9000")
    access := envOr("MINIO_ACCESS_KEY", "minioadmin")
    secret := envOr("MINIO_SECRET_KEY", "minioadmin")
    bucket := envOr("MINIO_BUCKET", "users")

    cli, err := minio.New(endpoint, &minio.Options{
        Creds:  credentials.NewStaticV4(access, secret, ""),
        Secure: false,
    })
    if err != nil {
        return nil, err
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    exists, err := cli.BucketExists(ctx, bucket)
    if err != nil {
        return nil, err
    }
    if !exists {
        if err := cli.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
            return nil, err
        }
        slog.Info("created bucket", "name", bucket)
    }

    return &IntegrationService{client: cli, bucket: bucket}, nil
}

func (s *IntegrationService) Put(ctx context.Context, name string, r io.Reader, size int64, contentType string) error {
    _, err := s.client.PutObject(ctx, s.bucket, name, r, size, minio.PutObjectOptions{ContentType: contentType})
    if err != nil {
        return fmt.Errorf("put object: %w", err)
    }
    return nil
}

func (s *IntegrationService) Get(ctx context.Context, name string) (io.ReadCloser, error) {
    obj, err := s.client.GetObject(ctx, s.bucket, name, minio.GetObjectOptions{})
    if err != nil {
        return nil, err
    }
    if _, err := obj.Stat(); err != nil {
        obj.Close()
        return nil, err
    }
    return obj, nil
}

func envOr(k, def string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return def
}