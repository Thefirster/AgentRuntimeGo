package entities

import (
	"encoding/json"
	"time"
)

// StorageObject 记录 MinIO 中不可变对象的元数据索引。
type StorageObject struct {
	ID               string
	TenantID         string
	ObjectKind       StorageObjectKind
	Backend          StorageBackend
	Bucket           string
	ObjectKey        string
	StorageVersionID string
	SHA256           string
	SizeBytes        int64
	ContentType      string
	ETag             string
	ObjectMetadata   json.RawMessage
	CreatedAt        time.Time
}

func (o StorageObject) Validate() error {
	if err := validateRequired("tenant_id", o.TenantID, 128); err != nil {
		return err
	}
	if !o.ObjectKind.Valid() {
		return validationError("object_kind", "不是受支持的对象类型")
	}
	if !o.Backend.Valid() {
		return validationError("backend", "目前只支持 minio")
	}
	if err := validateRequired("bucket", o.Bucket, 255); err != nil {
		return err
	}
	if err := validateRelativePath("object_key", o.ObjectKey); err != nil {
		return err
	}
	if err := validateSHA256("sha256", o.SHA256); err != nil {
		return err
	}
	if o.SizeBytes < 0 {
		return validationError("size_bytes", "不能为负数")
	}
	if err := validateJSON("object_metadata_json", o.ObjectMetadata); err != nil {
		return err
	}
	return nil
}
