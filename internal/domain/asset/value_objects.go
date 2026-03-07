package asset

type StorageLocation struct {
	/*
		storage_provider
		bucket
		key
		region
	*/
}

type AssetMetadata struct {
	// File and media metadata + other things
}

type FileMetadata struct {
	/*
		mime_type
		extension
		size
		checksum
		encoding
	*/
}

type MediaMetadata struct {
	// width
	// height
	// duration
	// bitrate
	// frame_rate
	// pages
}

/*

AssetAccessPolicy
-----------------
id
asset_id
access_type
principal_type
principal_id

AssetAuditLog
-------------
id
asset_id
action
actor_type
actor_id
metadata
created_at

Actions:
uploaded
linked
unlinked
version_created
deleted
restored
access_changed


*/
