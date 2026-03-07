package asset

import "time"

/*
todo: move to README.md
Asset Service Responsibilities
- Register uploaded files
- Store metadata
- Manage file lifecycle
- Track relationships between assets and domain entities
- Manage variants/derivatives
- Enforce governance (ownership, deletion rules)
- Enable reuse

Not Responsible For
- Binary storage (S3)
- Media processing pipelines
- Content/business domain logic
*/

// Represents a logical digital asset, independent of physical storage.
// e.g. “Product image”, “User avatar”, “Invoice PDF”.
// Main/Primary aggregate / aggregate root
type Asset struct {
	id               string // todo: AssetID value object?
	typ              string // todo: AssetType value object. image, video, document, archive, generic, unknown, etc.
	status           string // todo: AssetStatus value object. active, archived, deleted, quarantined.
	ownerType        string // todo: value object. user, system, organization, service.
	ownerID          string // todo: value object
	visibility       string // todo: value object. Shouldn't this be specified by a permission service or something?. private, internal, public, etc.
	retentionPolicy  string // todo: value object
	currentVersionID string // todo: AssetVersionID?

	// todo: add tags & refs like zhinux-note? marketing, profile, invoice, legal, etc.

	createdBy string // todo: ExternalRef (platform shared package)
	createdAt time.Time
	updatedAt time.Time
	deletedAt *time.Time
}

// todo: Extract to separate domain(directory) or here next to this file in a new file?
// Physical file. Tracks file replacements / updates without
// breaking references.
// - Allows version history
// - Enables rollback
// - Supports migration between storage providers
type AssetVersion struct {
	id               string
	assetID          string
	versionNumber    uint
	storageProvider  string // didn't assume S3 for ever(S3, URL/URI, Local, FileSystem, etc.)
	storageBucket    string // todo: How about local or filesystem uploaded files that are not s3?
	storageKey       string // todo: add URL to support non-uploaded assets?
	checksum         string
	size             uint
	mimeType         string // todo: MimeType value object?
	displayName      string
	filename         string
	extension        string
	originalFilename string
	uploadedBy       string // todo: external ref
	uploadedAt       time.Time
}

// todo: Extract to separate domain???
// Tracks where the asset is used in the system. Critical for
// preventing accidental deletion.
type AssetUsage struct {
	/*
		AssetUsage
		----------
		id
		asset_id
		entity_type
		entity_id
		usage_role
		created_at
		created_by
	*/
	assetID    string // todo: AssetID value object?
	entityType string
	entityID   string
	role       string // todo: AssetRole value object?
}

// Represents derived versions of the same file. e.g. thumbnail,
// small, medium, large, web, mobile, preview, compressed, webp,
// transcoded_video, etc.
type AssetVariant struct {
	/*
		AssetVariant
		------------
		id
		asset_version_id
		variant_type
		storage_key
		size
		mime_type
		checksum
		width // todo: use metadata structs already defined?
		height // todo: use metadata structs already defined?
		duration // todo: use metadata structs already defined?
		created_at
	*/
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

// todo: Supporting entities AssetTag, AssetAccessPolicy, AssetAuditLog
