package storage

import (
	"context"
	"f2-storage-gateway/internal/config"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIOClient struct {
	client *minio.Client
	bucket string
}

func NewMinIOClient() (*MinIOClient, error) {
	client, err := minio.New(config.App.MinIO.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.App.MinIO.AccessKey, config.App.MinIO.SecretKey, ""),
		Secure: config.App.MinIO.UseSSL,
	})
	if err != nil {
		return nil, err
	}
	return &MinIOClient{
		client: client,
		bucket: config.App.MinIO.Bucket,
	}, nil
}

func (m *MinIOClient) EnsureBucket() error {
	ctx := context.Background()
	exists, err := m.client.BucketExists(ctx, m.bucket)
	if err != nil {
		return err
	}
	if !exists {
		return m.client.MakeBucket(ctx, m.bucket, minio.MakeBucketOptions{})
	}
	return nil
}

func (m *MinIOClient) Upload(objectName string, reader io.Reader, size int64, contentType string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
	defer cancel()

	_, err := m.client.PutObject(ctx, m.bucket, objectName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

type MultipartUpload struct {
	UploadID   string
	ObjectName string
}

func (m *MinIOClient) CreateMultipartUpload(objectName, contentType string) (*MultipartUpload, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	uploadID, err := m.client.NewMultipartUpload(
		ctx,
		m.bucket,
		objectName,
		minio.PutObjectOptions{ContentType: contentType},
	)
	if err != nil {
		return nil, err
	}
	return &MultipartUpload{
		UploadID:   uploadID,
		ObjectName: objectName,
	}, nil
}

type CompletedPart struct {
	PartNumber int
	ETag       string
}

func (m *MinIOClient) UploadPart(
	upload *MultipartUpload,
	partNumber int,
	reader io.Reader,
	size int64,
) (*CompletedPart, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Hour)
	defer cancel()

	part, err := m.client.PutObjectPart(
		ctx,
		m.bucket,
		upload.ObjectName,
		upload.UploadID,
		partNumber,
		reader,
		size,
		minio.PutObjectPartOptions{},
	)
	if err != nil {
		return nil, err
	}
	return &CompletedPart{
		PartNumber: part.PartNumber,
		ETag:       part.ETag,
	}, nil
}

func (m *MinIOClient) CompleteMultipartUpload(upload *MultipartUpload, parts []CompletedPart) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	mparts := make([]minio.CompletePart, len(parts))
	for i, p := range parts {
		mparts[i] = minio.CompletePart{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
		}
	}

	_, err := m.client.CompleteMultipartUpload(
		ctx,
		m.bucket,
		upload.ObjectName,
		upload.UploadID,
		mparts,
	)
	return err
}

func (m *MinIOClient) AbortMultipartUpload(upload *MultipartUpload) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	return m.client.AbortMultipartUpload(
		ctx,
		m.bucket,
		upload.ObjectName,
		upload.UploadID,
	)
}

func (m *MinIOClient) AbortUploadByID(objectName, uploadID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	return m.client.AbortMultipartUpload(
		ctx,
		m.bucket,
		objectName,
		uploadID,
	)
}

type IncompleteUpload struct {
	ObjectName string
	UploadID   string
	Initiated  time.Time
}

func (m *MinIOClient) ListIncompleteUploads() ([]IncompleteUpload, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	var uploads []IncompleteUpload
	s3uploads := m.client.ListIncompleteUploads(ctx, m.bucket, "", true, ctx.Done())

	for upload := range s3uploads {
		if upload.Err != nil {
			return nil, upload.Err
		}
		uploads = append(uploads, IncompleteUpload{
			ObjectName: upload.Key,
			UploadID:   upload.UploadID,
			Initiated:  upload.Initiated,
		})
	}
	return uploads, nil
}

func (m *MinIOClient) Download(objectName string) (io.ReadCloser, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Hour)

	obj, err := m.client.GetObject(ctx, m.bucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		cancel()
		return nil, err
	}

	return &timeoutReadCloser{
		ReadCloser: obj,
		cancel:     cancel,
	}, nil
}

type timeoutReadCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (t *timeoutReadCloser) Close() error {
	t.cancel()
	return t.ReadCloser.Close()
}

func (m *MinIOClient) Delete(objectName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	return m.client.RemoveObject(ctx, m.bucket, objectName, minio.RemoveObjectOptions{})
}

func (m *MinIOClient) GetObjectSize(objectName string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	info, err := m.client.StatObject(ctx, m.bucket, objectName, minio.StatObjectOptions{})
	if err != nil {
		return 0, err
	}
	return info.Size, nil
}
