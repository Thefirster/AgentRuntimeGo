package entities

import (
	"encoding/json"
	"time"
)

// AGUIComponent 描述一个前端组件在特定界面上的具体版本。
type AGUIComponent struct {
	ID              string
	TenantID        string
	ComponentKey    string
	Name            string
	DisplayName     string
	Version         string
	Surface         string
	Status          AGUIComponentStatus
	StorageObjectID string
	Summary         json.RawMessage
	ManifestSHA256  string
	BundleDigest    string
	Enabled         bool
	PublishedAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (c AGUIComponent) Validate() error {
	if err := validateRequired("tenant_id", c.TenantID, 128); err != nil {
		return err
	}
	if !componentKey.MatchString(c.ComponentKey) {
		return validationError("component_key", "包含不支持的字符")
	}
	if err := validateRequired("name", c.Name, 128); err != nil {
		return err
	}
	if err := validateOptional("display_name", c.DisplayName, 256); err != nil {
		return err
	}
	if err := validateVersion(c.Version); err != nil {
		return err
	}
	if err := validateRequired("surface", c.Surface, 128); err != nil {
		return err
	}
	if !c.Status.Valid() {
		return validationError("status", "不是受支持的组件状态")
	}
	if err := validateRequired("storage_object_id", c.StorageObjectID, 128); err != nil {
		return err
	}
	if err := validateJSON("summary_json", c.Summary); err != nil {
		return err
	}
	if err := validateSHA256("manifest_sha256", c.ManifestSHA256); err != nil {
		return err
	}
	if c.BundleDigest != "" {
		if err := validateSHA256("bundle_digest", c.BundleDigest); err != nil {
			return err
		}
	}
	return nil
}
