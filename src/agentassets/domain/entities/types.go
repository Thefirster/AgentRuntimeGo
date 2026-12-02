// Package entities 包含映射到 LLM Runtime 数据表的领域实体。
package entities

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// CapabilityKind 标识能力包所代表的行为类型。
type CapabilityKind string

const (
	CapabilityKindSkill CapabilityKind = "skill"
	CapabilityKindTool  CapabilityKind = "tool"
	CapabilityKindMCP   CapabilityKind = "mcp"
)

func (k CapabilityKind) Valid() bool {
	switch k {
	case CapabilityKindSkill, CapabilityKindTool, CapabilityKindMCP:
		return true
	default:
		return false
	}
}

// CapabilityVersionStatus 表示持久化的能力版本状态。
type CapabilityVersionStatus string

const (
	CapabilityVersionDraft     CapabilityVersionStatus = "draft"
	CapabilityVersionValidated CapabilityVersionStatus = "validated"
	CapabilityVersionPublished CapabilityVersionStatus = "published"
	CapabilityVersionRevoked   CapabilityVersionStatus = "revoked"
)

func (s CapabilityVersionStatus) Valid() bool {
	switch s {
	case CapabilityVersionDraft,
		CapabilityVersionValidated,
		CapabilityVersionPublished,
		CapabilityVersionRevoked:
		return true
	default:
		return false
	}
}

// StorageObjectKind 防止能力包和 AG-UI 组件误引用彼此的对象类型。
type StorageObjectKind string

const (
	StorageObjectKindCapabilityPackage StorageObjectKind = "capability_package"
	StorageObjectKindAGUIComponent     StorageObjectKind = "agui_component"
)

func (k StorageObjectKind) Valid() bool {
	switch k {
	case StorageObjectKindCapabilityPackage, StorageObjectKindAGUIComponent:
		return true
	default:
		return false
	}
}

type StorageBackend string

const StorageBackendMinIO StorageBackend = "minio"

func (b StorageBackend) Valid() bool {
	return b == StorageBackendMinIO
}

type AGUIComponentStatus string

const (
	AGUIComponentDraft     AGUIComponentStatus = "draft"
	AGUIComponentPublished AGUIComponentStatus = "published"
	AGUIComponentDisabled  AGUIComponentStatus = "disabled"
)

func (s AGUIComponentStatus) Valid() bool {
	switch s {
	case AGUIComponentDraft, AGUIComponentPublished, AGUIComponentDisabled:
		return true
	default:
		return false
	}
}

var (
	versionPattern = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]{0,127}$`)
	componentKey   = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]{0,191}$`)
	sha256Pattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// ValidationError 标识实体中不合法的字段。
type ValidationError struct {
	Field   string
	Problem string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Problem
	}
	return fmt.Sprintf("%s：%s", e.Field, e.Problem)
}

func validationError(field, problem string) error {
	return &ValidationError{Field: field, Problem: problem}
}

func validateRequired(field, value string, maxChars int) error {
	if strings.TrimSpace(value) == "" {
		return validationError(field, "不能为空")
	}
	if utf8.RuneCountInString(value) > maxChars {
		return validationError(field, "长度超过限制")
	}
	return nil
}

func validateOptional(field, value string, maxChars int) error {
	if value == "" {
		return nil
	}
	if utf8.RuneCountInString(value) > maxChars {
		return validationError(field, "长度超过限制")
	}
	return nil
}

func validateRelativePath(field, value string) error {
	if err := validateRequired(field, value, 1024); err != nil {
		return err
	}
	if strings.HasPrefix(value, "/") || strings.Contains(value, `\`) {
		return validationError(field, "必须是使用斜杠分隔的相对路径")
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return validationError(field, "包含非法路径段")
		}
	}
	return nil
}

func validateVersion(value string) error {
	if !versionPattern.MatchString(value) {
		return validationError("version", "包含不支持的字符")
	}
	return nil
}

func validateSHA256(field, value string) error {
	if !sha256Pattern.MatchString(value) {
		return validationError(field, "必须是 64 个小写十六进制字符")
	}
	return nil
}

func validateJSON(field string, value json.RawMessage) error {
	if len(value) == 0 || !json.Valid(value) {
		return validationError(field, "必须包含合法的 JSON")
	}
	return nil
}
