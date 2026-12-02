package domain

import (
	"context"

	"src/agentassets/domain/entities"
)

// CapabilityRepository 持久化能力身份和不可变版本。
// 实现必须校验租户归属，以及当前版本是否属于对应能力。
type CapabilityRepository interface {
	CreatePackage(ctx context.Context, pkg entities.CapabilityPackage) (entities.CapabilityPackage, error)
	UpdatePackage(ctx context.Context, pkg entities.CapabilityPackage) error
	FindPackageByID(ctx context.Context, tenantID, id string) (*entities.CapabilityPackage, error)
	FindPackageByIdentity(
		ctx context.Context,
		tenantID string,
		kind entities.CapabilityKind,
		namespace string,
		name string,
	) (*entities.CapabilityPackage, error)

	CreateVersion(ctx context.Context, version entities.CapabilityVersion) (entities.CapabilityVersion, error)
	FindVersionByID(ctx context.Context, tenantID, id string) (*entities.CapabilityVersion, error)
	FindVersionByNumber(
		ctx context.Context,
		tenantID string,
		capabilityID string,
		version string,
	) (*entities.CapabilityVersion, error)
	ListVersions(ctx context.Context, tenantID, capabilityID string) ([]entities.CapabilityVersion, error)
	SetActiveVersion(ctx context.Context, tenantID, capabilityID, versionID string) error
}

type StorageObjectRepository interface {
	Create(ctx context.Context, object entities.StorageObject) (entities.StorageObject, error)
	FindByID(ctx context.Context, tenantID, id string) (*entities.StorageObject, error)
}

type AGUIComponentRepository interface {
	Create(ctx context.Context, component entities.AGUIComponent) (entities.AGUIComponent, error)
	Update(ctx context.Context, component entities.AGUIComponent) error
	FindByID(ctx context.Context, tenantID, id string) (*entities.AGUIComponent, error)
	FindByIdentity(
		ctx context.Context,
		tenantID string,
		componentKey string,
		version string,
		surface string,
	) (*entities.AGUIComponent, error)
}
