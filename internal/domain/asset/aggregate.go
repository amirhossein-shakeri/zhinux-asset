package asset

import "time"

type Asset struct {
	id         string // todo: AssetID value object?
	storageKey string // S3
	mimeType   string // todo: MimeType value object?
	size       uint
	uploadedBy string // todo: ExternalRef value object? (platform shared package)

	createdAt time.Time
	updatedAt time.Time
	deletedAt *time.Time
}

// todo: Extract to separate domain???
type AssetUsage struct {
	assetID    string // todo: AssetID value object?
	entityType string
	entityID   string
	role       string // todo: AssetRole value object?
}

// todo: Extract to vlaue_object.go of asset (or asset usage if separate domain)
type AssetRole string

const (
	AssetRoleAvatar          AssetRole = "avatar"
	AssetRoleThumbnail       AssetRole = "thumbnail"
	AssetRoleBanner          AssetRole = "banner"
	AssetRoleGallerImage     AssetRole = "gallery_image"
	AssetRoleAttachment      AssetRole = "attachment"
	AssetRoleDocument        AssetRole = "document"
	AssetRolePreview         AssetRole = "preview"
	AssetRoleCover           AssetRole = "cover"
	AssetRoleBackground      AssetRole = "background"
	AssetRoleIcon            AssetRole = "icon"
	AssetRoleLogo            AssetRole = "logo"
	AssetRoleExportFile      AssetRole = "export_file"
	AssetRoleImportFile      AssetRole = "import_file"
	AssetRoleBackup          AssetRole = "backup"
	AssetRoleGeneratedReport AssetRole = "generated_report"
)
