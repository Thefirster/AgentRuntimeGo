package entities

import (
	"time"
)

// CapabilityPackage 表示一个 Skill、Tool 或 MCP Server 的稳定身份，
// 所有版本共享该身份。
type CapabilityPackage struct {
	ID              string
	TenantID        string
	Kind            CapabilityKind
	Namespace       string
	Name            string
	DisplayName     string
	Description     string
	ActiveVersionID *string
	Enabled         bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (p CapabilityPackage) Validate() error {
	if err := validateRequired("tenant_id", p.TenantID, 128); err != nil {
		return err
	}
	if !p.Kind.Valid() {
		return validationError("kind", "必须是 skill、tool 或 mcp")
	}
	if err := validateRequired("namespace", p.Namespace, 128); err != nil {
		return err
	}
	if err := validateRequired("name", p.Name, 128); err != nil {
		return err
	}
	if err := validateOptional("display_name", p.DisplayName, 256); err != nil {
		return err
	}
	if p.ActiveVersionID != nil {
		if err := validateRequired("active_version_id", *p.ActiveVersionID, 128); err != nil {
			return err
		}
	}
	return nil
}
