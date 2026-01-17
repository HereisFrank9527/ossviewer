package storage

import (
	"context"
	"io"
	"time"
)

// ObjectInfo 存储对象信息
type ObjectInfo struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	ETag         string    `json:"etag"`
	ContentType  string    `json:"content_type"`
	IsDir        bool      `json:"is_dir"`
}

// ObjectStorage 对象存储接口，支持多 OSS 提供商
type ObjectStorage interface {
	// 设置认证信息
	SetCredentials(accessKey, secretKey, endpoint string) error

	// 上传文件，返回进度 channel
	Upload(ctx context.Context, bucketName, objectKey, filePath string) (progress chan int, error)

	// 下载文件，返回进度 channel
	Download(ctx context.Context, bucketName, objectKey, savePath string) (progress chan int, error)

	// 删除对象
	Delete(ctx context.Context, bucketName, objectKey string) error

	// 列出对象
	ListObjects(ctx context.Context, bucketName, prefix string) ([]ObjectInfo, error)

	// 获取对象信息
	GetObjectInfo(ctx context.Context, bucketName, objectKey string) (*ObjectInfo, error)

	// 获取对象读取器
	GetObjectReader(ctx context.Context, bucketName, objectKey string) (io.ReadCloser, error)

	// 批量删除对象
	BatchDelete(ctx context.Context, bucketName string, keys []string) error

	// 创建存储桶
	CreateBucket(ctx context.Context, bucketName string) error

	// 检查存储桶是否存在
	BucketExists(ctx context.Context, bucketName string) (bool, error)
}