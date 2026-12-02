package domain

import (
	"errors"
)

var (
	ErrNotFound       = errors.New("领域对象不存在")
	ErrConflict       = errors.New("领域对象发生冲突")
	ErrInvalidState   = errors.New("领域状态无效")
	ErrVersionLocked  = errors.New("能力版本不可修改")
	ErrTenantMismatch = errors.New("租户不匹配")
)
