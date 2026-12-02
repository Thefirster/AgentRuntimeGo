// Package storage 定义运行时使用的对象文件存储边界。
//
// 领域层和应用层依赖这里的接口。基础设施层可以使用 MinIO、S3 或本地测试
// 存储实现该接口，而不需要修改领域模型。
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrInvalidObjectRef = errors.New("对象引用无效")
	ErrObjectNotFound   = errors.New("对象不存在")
	ErrObjectExists     = errors.New("对象已存在")
	ErrHashMismatch     = errors.New("对象哈希不匹配")
)

var (
	bucketNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)
	ipv4LikePattern   = regexp.MustCompile(`^(?:[0-9]{1,3}\.){3}[0-9]{1,3}$`)
)

// ObjectRef 标识一个不可变对象，不保存临时预签名 URL。
type ObjectRef struct {
	Bucket string
	Key    string
}

func (r ObjectRef) Validate() error {
	if !bucketNamePattern.MatchString(r.Bucket) {
		return fmt.Errorf("%w：bucket 名称 %q 不合法", ErrInvalidObjectRef, r.Bucket)
	}
	if strings.Contains(r.Bucket, "..") {
		return fmt.Errorf("%w：bucket 名称不能包含连续的点", ErrInvalidObjectRef)
	}
	if strings.Contains(r.Bucket, ".-") || strings.Contains(r.Bucket, "-.") {
		return fmt.Errorf("%w：bucket 名称不能包含相邻的点和短横线", ErrInvalidObjectRef)
	}
	if ipv4LikePattern.MatchString(r.Bucket) {
		return fmt.Errorf("%w：bucket 名称不能使用 IPv4 地址格式", ErrInvalidObjectRef)
	}
	if r.Key == "" || strings.HasPrefix(r.Key, "/") {
		return fmt.Errorf("%w：对象 key 不能为空，并且必须是相对路径", ErrInvalidObjectRef)
	}
	if utf8.RuneCountInString(r.Key) > 1024 {
		return fmt.Errorf("%w：对象 key 长度不能超过 1024 个字符", ErrInvalidObjectRef)
	}
	if strings.Contains(r.Key, `\`) {
		return fmt.Errorf("%w：对象 key 不能包含反斜杠", ErrInvalidObjectRef)
	}

	for _, segment := range strings.Split(r.Key, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("%w：对象 key 包含非法路径段", ErrInvalidObjectRef)
		}
	}

	return nil
}

// PutOptions 描述存储行为和数据完整性要求。
type PutOptions struct {
	ContentType    string
	Metadata       map[string]string
	ExpectedSHA256 string
	Overwrite      bool
}

// ObjectInfo 表示已存储对象的持久标识和校验信息。
type ObjectInfo struct {
	Ref          ObjectRef
	VersionID    string
	ETag         string
	SHA256       string
	SizeBytes    int64
	ContentType  string
	LastModified time.Time
}

// ObjectStore 是基础设施层由 MinIO 实现的存储端口。
// 实现必须校验 ExpectedSHA256，并且只有明确设置 PutOptions.Overwrite 时才
// 允许覆盖已有对象。
type ObjectStore interface {
	Put(
		ctx context.Context,
		ref ObjectRef,
		reader io.Reader,
		sizeBytes int64,
		options PutOptions,
	) (ObjectInfo, error)

	Open(ctx context.Context, ref ObjectRef) (io.ReadCloser, error)
	Stat(ctx context.Context, ref ObjectRef) (ObjectInfo, error)
	Delete(ctx context.Context, ref ObjectRef) error
}
