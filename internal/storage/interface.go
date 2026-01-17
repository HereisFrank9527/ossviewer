package storage

import (
	"context"
	"io"
	"time"
)

// ObjectInfo 表示对象存储中的对象信息
type ObjectInfo struct {
	Key          string    // 对象键名
	Size         int64     // 对象大小（字节）
	LastModified time.Time // 最后修改时间
	ETag         string    // ETag
	ContentType  string    // Content-Type
}

// ObjectStorage 定义了对象存储的通用接口
type ObjectStorage interface {
	// SetCredentials 设置访问凭证
	SetCredentials(accessKey, secretKey, endpoint string) error

	// Upload 上传文件到对象存储
	// bucketName: 存储桶名称
	// objectKey: 对象键名
	// filePath: 本地文件路径
	Upload(ctx context.Context, bucketName, objectKey, filePath string) error

	// Download 从对象存储下载文件
	// bucketName: 存储桶名称
	// objectKey: 对象键名
	// savePath: 本地保存路径
	Download(ctx context.Context, bucketName, objectKey, savePath string) error

	// Delete 删除对象存储中的文件
	// bucketName: 存储桶名称
	// objectKey: 对象键名
	Delete(ctx context.Context, bucketName, objectKey string) error

	// ListObjects 列出存储桶中的对象
	// bucketName: 存储桶名称
	// prefix: 对象键名前缀，用于筛选
	ListObjects(ctx context.Context, bucketName, prefix string) ([]ObjectInfo, error)

	// GetObjectInfo 获取对象信息
	// bucketName: 存储桶名称
	// objectKey: 对象键名
	GetObjectInfo(ctx context.Context, bucketName, objectKey string) (*ObjectInfo, error)

	// GetObjectReader 获取对象的读取流
	// bucketName: 存储桶名称
	// objectKey: 对象键名
	// 返回的 io.ReadCloser 需要调用者负责关闭
	GetObjectReader(ctx context.Context, bucketName, objectKey string) (io.ReadCloser, error)
}