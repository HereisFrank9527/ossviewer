package aliyun

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/ossviewer/ossviewer/internal/storage"
)

// AliyunStorage 实现了 ObjectStorage 接口的阿里云 OSS 存储
type AliyunStorage struct {
	client *oss.Client
	config *Config
}

// Config 包含阿里云 OSS 的配置信息
type Config struct {
	AccessKey string
	SecretKey string
	Endpoint  string
}

// New 创建一个新的阿里云存储实例
func New() *AliyunStorage {
	return &AliyunStorage{
		config: &Config{},
	}
}

// SetCredentials 设置阿里云 OSS 的访问凭证
func (a *AliyunStorage) SetCredentials(accessKey, secretKey, endpoint string) error {
	a.config.AccessKey = accessKey
	a.config.SecretKey = secretKey
	a.config.Endpoint = endpoint

	// 创建 OSS 客户端
	client, err := oss.New(endpoint, accessKey, secretKey)
	if err != nil {
		return fmt.Errorf("failed to create OSS client: %w", err)
	}

	a.client = client
	return nil
}

// Upload 上传文件到阿里云 OSS
func (a *AliyunStorage) Upload(ctx context.Context, bucketName, objectKey, filePath string) error {
	if a.client == nil {
		return fmt.Errorf("OSS client not initialized")
	}

	bucket, err := a.client.Bucket(bucketName)
	if err != nil {
		return fmt.Errorf("failed to get bucket: %w", err)
	}

	err = bucket.PutObjectFromFile(objectKey, filePath)
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	return nil
}

// Download 从阿里云 OSS 下载文件
func (a *AliyunStorage) Download(ctx context.Context, bucketName, objectKey, savePath string) error {
	if a.client == nil {
		return fmt.Errorf("OSS client not initialized")
	}

	bucket, err := a.client.Bucket(bucketName)
	if err != nil {
		return fmt.Errorf("failed to get bucket: %w", err)
	}

	// 创建保存目录
	dir := filepath.Dir(savePath)
	if err := a.ensureDir(dir); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	err = bucket.GetObjectToFile(objectKey, savePath)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}

	return nil
}

// Delete 删除阿里云 OSS 中的文件
func (a *AliyunStorage) Delete(ctx context.Context, bucketName, objectKey string) error {
	if a.client == nil {
		return fmt.Errorf("OSS client not initialized")
	}

	bucket, err := a.client.Bucket(bucketName)
	if err != nil {
		return fmt.Errorf("failed to get bucket: %w", err)
	}

	err = bucket.DeleteObject(objectKey)
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}

	return nil
}

// ListObjects 列出阿里云 OSS 存储桶中的对象
func (a *AliyunStorage) ListObjects(ctx context.Context, bucketName, prefix string) ([]storage.ObjectInfo, error) {
	if a.client == nil {
		return nil, fmt.Errorf("OSS client not initialized")
	}

	bucket, err := a.client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to get bucket: %w", err)
	}

	// 设置列举参数
	marker := ""
	var objects []storage.ObjectInfo

	for {
		lor, err := bucket.ListObjects(oss.Marker(marker), oss.Prefix(prefix))
		if err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", err)
		}

		// 转换对象信息
		for _, object := range lor.Objects {
			objects = append(objects, storage.ObjectInfo{
				Key:          object.Key,
				Size:         object.Size,
				LastModified: object.LastModified,
				ETag:         object.ETag,
			})
		}

		// 检查是否还有更多对象
		if !lor.IsTruncated {
			break
		}

		marker = lor.NextMarker
	}

	return objects, nil
}

// GetObjectInfo 获取阿里云 OSS 对象信息
func (a *AliyunStorage) GetObjectInfo(ctx context.Context, bucketName, objectKey string) (*storage.ObjectInfo, error) {
	if a.client == nil {
		return nil, fmt.Errorf("OSS client not initialized")
	}

	bucket, err := a.client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to get bucket: %w", err)
	}

	props, err := bucket.GetObjectDetailedMeta(objectKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get object info: %w", err)
	}

	// 获取对象元数据
	size := props.Get("Content-Length")
	contentType := props.Get("Content-Type")
	etag := props.Get("Etag")
	lastModified := props.Get("Last-Modified")

	info := &storage.ObjectInfo{
		Key:         objectKey,
		ContentType: contentType,
		ETag:        etag,
	}

	// TODO: 解析 size 和 lastModified
	_ = size
	_ = lastModified

	return info, nil
}

// GetObjectReader 获取阿里云 OSS 对象的读取流
func (a *AliyunStorage) GetObjectReader(ctx context.Context, bucketName, objectKey string) (io.ReadCloser, error) {
	if a.client == nil {
		return nil, fmt.Errorf("OSS client not initialized")
	}

	bucket, err := a.client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to get bucket: %w", err)
	}

	reader, err := bucket.GetObject(objectKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get object reader: %w", err)
	}

	return reader, nil
}

// ensureDir 确保目录存在
func (a *AliyunStorage) ensureDir(dir string) error {
	// 这里可以实现目录创建逻辑
	return nil
}