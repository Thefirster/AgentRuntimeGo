package entities

import (
	"encoding/json"
	"time"
)

// CapabilityVersion 表示不可变的能力包版本。
// 创建后只允许修改生命周期字段。
type CapabilityVersion struct {
	ID              string
	TenantID        string
	CapabilityID    string
	Version         string
	Status          CapabilityVersionStatus
	StorageObjectID string
	EntryPath       string
	SchemaVersion   string
	ManifestSummary json.RawMessage
	ManifestSHA256  string
	SourceURI       string
	ValidatedAt     *time.Time
	PublishedAt     *time.Time
	RevokedAt       *time.Time
	CreatedAt       time.Time
}

func (v CapabilityVersion) Validate() error {
	if err := validateRequired("tenant_id", v.TenantID, 128); err != nil {
		return err
	}
	if err := validateRequired("capability_id", v.CapabilityID, 128); err != nil {
		return err
	}
	if err := validateVersion(v.Version); err != nil {
		return err
	}
	if !v.Status.Valid() {
		return validationError("status", "不是受支持的能力版本状态")
	}
	if err := validateRequired("storage_object_id", v.StorageObjectID, 128); err != nil {
		return err
	}
	if err := validateRelativePath("entry_path", v.EntryPath); err != nil {
		return err
	}
	if err := validateRequired("schema_version", v.SchemaVersion, 64); err != nil {
		return err
	}
	if err := validateJSON("manifest_summary_json", v.ManifestSummary); err != nil {
		return err
	}
	if err := validateSHA256("manifest_sha256", v.ManifestSHA256); err != nil {
		return err
	}
	return nil
}

// CanTransitionTo 判断当前版本是否允许进入下一个状态。
// revoked 是终止状态。
func (v CapabilityVersion) CanTransitionTo(next CapabilityVersionStatus) bool {
	switch v.Status {
	case CapabilityVersionDraft:
		return next == CapabilityVersionValidated || next == CapabilityVersionRevoked
	case CapabilityVersionValidated:
		return next == CapabilityVersionPublished || next == CapabilityVersionRevoked
	case CapabilityVersionPublished:
		return next == CapabilityVersionRevoked
	case CapabilityVersionRevoked:
		return false
	default:
		return false
	}
}
