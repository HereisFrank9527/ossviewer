package aliyun

import (
    "context"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "time"

    "github.com/aliyun/aliyun-oss-go-sdk/oss"
    "ossviewer/internal/logger"
    "ossviewer/internal/storage"
)

// AliyunStorage 阿里云 OSS 存储实现
type AliyunStorage struct {
    client     *oss.Client
    bucket     *oss.Bucket
    logger     *logger.Logger
    config     *Config
}

// Config 阿里云配置
type Config struct {
    AccessKeyID     string
    AccessKeySecret string
    Endpoint        string
    BucketName      string
    SecurityToken   string
    Region          string
}

// NewAliyunStorage 创建新的阿里云存储实例
func NewAliyunStorage(config *Config) (*AliyunStorage, error) {
    logger := logger.NewLogger()

    // 创建 OSS 客户端
    client, err := oss.New(config.Endpoint, config.AccessKeyID, config.AccessKeySecret, oss.SecurityToken(config.SecurityToken))
    if err != nil {
        logger.Error("Failed to create OSS client", "error", err)
        return nil, fmt.Errorf("failed to create OSS client: %w", err)
    }

    // 获取存储桶实例
    bucket, err := client.Bucket(config.BucketName)
    if err != nil {
        logger.Error("Failed to get bucket", "error", err)
        return nil, fmt.Errorf("failed to get bucket: %w", err)
    }

    storage := &AliyunStorage{
        client:   client,
        bucket:   bucket,
        logger:   logger,
        config:   config,
    }

    logger.Info("Aliyun OSS storage initialized", "bucket", config.BucketName, "endpoint", config.Endpoint)
    return storage, nil
}

// SetCredentials 设置认证信息
func (a *AliyunStorage) SetCredentials(accessKey, secretKey, endpoint string) error {
    a.config.AccessKeyID = accessKey
    a.config.AccessKeySecret = secretKey
    a.config.Endpoint = endpoint

    // 重新创建客户端
    client, err := oss.New(endpoint, accessKey, secretKey)
    if err != nil {
        return fmt.Errorf("failed to create OSS client: %w", err)
    }

    a.client = client
    a.logger.Info("Credentials updated", "endpoint", endpoint)
    return nil
}

// Upload 上传文件
func (a *AliyunStorage) Upload(ctx context.Context, bucketName, objectKey, filePath string) (progress chan int, error) {
    progress = make(chan int, 100)

    go func() {
        defer close(progress)

        // 检查文件是否存在
        if _, err := os.Stat(filePath); os.IsNotExist(err) {
            a.logger.Error("File not found", "file", filePath)
            return
        }

        // 上传文件
        _, err := a.bucket.PutObjectFromFile(objectKey, filePath, oss.Progress(&progressTracker{progress: progress}))
        if err != nil {
            a.logger.Error("Failed to upload file", "error", err, "file", filePath, "key", objectKey)
            return
        }

        // 发送完成信号
        progress <- 100
        a.logger.Info("File uploaded successfully", "file", filePath, "key", objectKey)
    }()

    return progress, nil
}

// Download 下载文件
func (a *AliyunStorage) Download(ctx context.Context, bucketName, objectKey, savePath string) (progress chan int, error) {
    progress = make(chan int, 100)

    // 确保目标目录存在
    if err := os.MkdirAll(filepath.Dir(savePath), 0755); err != nil {
        a.logger.Error("Failed to create directory", "dir", filepath.Dir(savePath), "error", err)
        return nil, fmt.Errorf("failed to create directory: %w", err)
    }

    go func() {
        defer close(progress)

        // 下载文件
        err := a.bucket.GetObjectToFile(objectKey, savePath, oss.Progress(&progressTracker{progress: progress}))
        if err != nil {
            a.logger.Error("Failed to download file", "error", err, "key", objectKey, "path", savePath)
            return
        }

        // 发送完成信号
        progress <- 100
        a.logger.Info("File downloaded successfully", "key", objectKey, "path", savePath)
    }()

    return progress, nil
}

// Delete 删除对象
func (a *AliyunStorage) Delete(ctx context.Context, bucketName, objectKey string) error {
    err := a.bucket.DeleteObject(objectKey)
    if err != nil {
        a.logger.Error("Failed to delete object", "error", err, "key", objectKey)
        return fmt.Errorf("failed to delete object: %w", err)
    }

    a.logger.Info("Object deleted successfully", "key", objectKey)
    return nil
}

// ListObjects 列出对象
func (a *AliyunStorage) ListObjects(ctx context.Context, bucketName, prefix string) ([]storage.ObjectInfo, error) {
    marker := ""
    allObjects := make([]storage.ObjectInfo, 0)

    for {
        // 列出对象
        lsRes, err := a.bucket.ListObjects(oss.Prefix(prefix), oss.Marker(marker), oss.MaxKeys(1000))
        if err != nil {
            a.logger.Error("Failed to list objects", "error", err, "prefix", prefix)
            return nil, fmt.Errorf("failed to list objects: %w", err)
        }

        // 转换对象信息
        for _, object := range lsRes.Objects {
            objectInfo := storage.ObjectInfo{
                Key:          object.Key,
                Size:         object.Size,
                LastModified: object.LastModified,
                ETag:         object.ETag,
                ContentType:  object.Type,
                IsDir:        object.Key[len(object.Key)-1:] == "/",
            }
            allObjects = append(allObjects, objectInfo)
        }

        // 检查是否还有更多对象
        if !lsRes.IsTruncated {
            break
        }

        marker = lsRes.NextMarker
    }

    a.logger.Info("Listed objects", "count", len(allObjects), "prefix", prefix)
    return allObjects, nil
}

// GetObjectInfo 获取对象信息
func (a *AliyunStorage) GetObjectInfo(ctx context.Context, bucketName, objectKey string) (*storage.ObjectInfo, error) {
    // 获取对象属性
    props, err := a.bucket.GetObjectDetailedMeta(objectKey)
    if err != nil {
        a.logger.Error("Failed to get object info", "error", err, "key", objectKey)
        return nil, fmt.Errorf("failed to get object info: %w", err)
    }

    // 解析大小
    contentLength := props.Get("Content-Length")
    var size int64
    if contentLength != "" {
        fmt.Sscanf(contentLength, "%d", &size)
    }

    // 解析最后修改时间
    lastModified := props.Get("Last-Modified")
    var lastModTime time.Time
    if lastModified != "" {
        lastModTime, _ = time.Parse(time.RFC1123, lastModified)
    }

    objectInfo := &storage.ObjectInfo{
        Key:          objectKey,
        Size:         size,
        LastModified: lastModTime,
        ETag:         props.Get("ETag"),
        ContentType:  props.Get("Content-Type"),
        IsDir:       objectKey[len(objectKey)-1:] == "/",
    }

    a.logger.Info("Got object info", "key", objectKey, "size", size)
    return objectInfo, nil
}

// GetObjectReader 获取对象读取器
func (a *AliyunStorage) GetObjectReader(ctx context.Context, bucketName, objectKey string) (io.ReadCloser, error) {
    body, err := a.bucket.GetObject(objectKey)
    if err != nil {
        a.logger.Error("Failed to get object reader", "error", err, "key", objectKey)
        return nil, fmt.Errorf("failed to get object reader: %w", err)
    }

    a.logger.Info("Got object reader", "key", objectKey)
    return body, nil
}

// BatchDelete 批量删除对象
func (a *AliyunStorage) BatchDelete(ctx context.Context, bucketName string, keys []string) error {
    // 构建删除请求
    delObjects := make([]oss.DeleteObject, len(keys))
    for i, key := range keys {
        delObjects[i] = oss.DeleteObject{Key: key}
    }

    // 执行批量删除
    _, err := a.bucket.DeleteObjects(delObjects)
    if err != nil {
        a.logger.Error("Failed to batch delete objects", "error", err, "count", len(keys))
        return fmt.Errorf("failed to batch delete objects: %w", err)
    }

    a.logger.Info("Batch delete completed", "count", len(keys))
    return nil
}

// CreateBucket 创建存储桶
func (a *AliyunStorage) CreateBucket(ctx context.Context, bucketName string) error {
    err := a.client.CreateBucket(bucketName)
    if err != nil {
        a.logger.Error("Failed to create bucket", "error", err, "bucket", bucketName)
        return fmt.Errorf("failed to create bucket: %w", err)
    }

    a.logger.Info("Bucket created successfully", "bucket", bucketName)
    return nil
}

// BucketExists 检查存储桶是否存在
func (a *AliyunStorage) BucketExists(ctx context.Context, bucketName string) (bool, error) {
    isExist, err := a.client.IsBucketExist(bucketName)
    if err != nil {
        a.logger.Error("Failed to check bucket existence", "error", err, "bucket", bucketName)
        return false, fmt.Errorf("failed to check bucket existence: %w", err)
    }

    a.logger.Info("Bucket existence checked", "bucket", bucketName, "exists", isExist)
    return isExist, nil
}

// progressTracker 进度跟踪器
type progressTracker struct {
    progress chan int
}

// Progress 实现进度回调接口
func (p *progressTracker) Progress(event oss.ProgressEvent) {
    switch event.EventType {
    case oss.TransferStartedEvent:
        // 开始传输
        p.progress <- 0
    case oss.TransferDataReceivedEvent:
        // 数据传输进度
        if event.TotalBytes > 0 {
            percent := int((event.RwBytes * 100) / event.TotalBytes)
            p.progress <- percent
        }
    case oss.TransferSucceededEvent:
        // 传输成功
        p.progress <- 100
    case oss.TransferFailedEvent:
        // 传输失败
        p.progress <- -1
    }
}