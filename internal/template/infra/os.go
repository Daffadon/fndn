package infra_template

import "strings"

const blobStorageInfraTemplate = `package storage_infra

import "github.com/minio/minio-go/v7"

type (
	__IFACE__ interface {
		Set(ctx context.Context, bucketName, objectPath string, reader io.Reader, objectSize int64) error
		Get(ctx context.Context, bucketName, objectPath string) (io.ReadCloser, error)
		Delete(ctx context.Context, bucketName, fileName string) error
		CreateBucketIfNotExist(ctx context.Context, bucketName string) error
		SetPolicy(ctx context.Context, bucketName, policy string) error
		GetPolicy(ctx context.Context, bucketName string) (string, error)
	}
	__STRUCT__ struct {
		client *minio.Client
	}
)

func __CTOR__(client *minio.Client) __IFACE__ {
	return &__STRUCT__{
		client: client,
	}
}

func (r *__STRUCT__) Set(ctx context.Context, bucketName, objectPath string, reader io.Reader, objectSize int64) error {
	_, err := r.client.PutObject(ctx, bucketName, objectPath, reader, objectSize, minio.PutObjectOptions{})
	return err
}

func (r *__STRUCT__) Get(ctx context.Context, bucketName, objectPath string) (io.ReadCloser, error) {
	object, err := r.client.GetObject(ctx, bucketName, objectPath, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	return object, nil
}

func (r *__STRUCT__) Delete(ctx context.Context, bucketName, fileName string) error {
	return r.client.RemoveObject(ctx, bucketName, fileName, minio.RemoveObjectOptions{})
}

func (r *__STRUCT__) CreateBucketIfNotExist(ctx context.Context, bucketName string) error {
	exists, err := r.client.BucketExists(ctx, bucketName)
	if err != nil {
		return err
	}
	if !exists {
		return r.client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
	}
	return nil
}

func (r *__STRUCT__) SetPolicy(ctx context.Context, bucketName, policy string) error {
	return r.client.SetBucketPolicy(ctx, bucketName, policy)
}

func (r *__STRUCT__) GetPolicy(ctx context.Context, bucketName string) (string, error) {
	return r.client.GetBucketPolicy(ctx, bucketName)
}
`

func blobStorageInfra(iface, ctor, structName string) string {
	return strings.NewReplacer(
		"__IFACE__", iface,
		"__CTOR__", ctor,
		"__STRUCT__", structName,
	).Replace(blobStorageInfraTemplate)
}

var (
	MinioInfraTemplate   = blobStorageInfra("MinioInfra", "NewMinioInfra", "minioInfra")
	RustfsInfraTemplate  = blobStorageInfra("RustfsInfra", "NewRustfsInfra", "rustfsInfra")
	SeaweedInfraTemplate = blobStorageInfra("SeaweedfsInfra", "NewSeaweedfsInfra", "seaweedfsInfra")
)
