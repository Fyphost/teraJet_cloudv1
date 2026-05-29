// Package models holds the shared domain types passed between repos,
// services, and handlers. They are deliberately framework-agnostic.
package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// User is a Fyphost account.
type User struct {
	ID            uuid.UUID
	Email         string
	EmailVerified bool
	DisplayName   string
	AvatarURL     string
	QuotaBytes    int64
	UsedBytes     int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Media is one upstream item we've ingested. Deduped via SourceURLHash.
type Media struct {
	ID             uuid.UUID
	Source         string // "terabox"
	SourceURL      string
	Name           string
	SizeBytes      int64
	ThumbnailURL   string // upstream thumbnail
	Mime           string
	DefaultQuality string
	ExtractedAt    time.Time
	// ExtractorMeta is the verbatim normalised extractor JSON, stored
	// in PostgreSQL as JSONB. json.RawMessage is recognised by pgx as a
	// JSON-typed value (not bytea).
	ExtractorMeta json.RawMessage
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// MediaVariant is a specific quality variant of a Media.
type MediaVariant struct {
	ID          uuid.UUID
	MediaID     uuid.UUID
	Quality     string // "360p", "480p", "720p", "1080p"
	Kind        string // "hls" | "mp4"
	UpstreamURL string
	Bytes       int64
	CreatedAt   time.Time
}

// SaveState is the lifecycle of a SavedMedia row.
type SaveState string

const (
	SaveStatePending     SaveState = "pending"
	SaveStateDownloading SaveState = "downloading"
	SaveStateReady       SaveState = "ready"
	SaveStateFailed      SaveState = "failed"
)

// SavedMedia is a user's permanently saved variant.
type SavedMedia struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	MediaID      uuid.UUID
	VariantID    uuid.UUID
	State        SaveState
	StoragePath  string
	Bytes        int64
	SHA256       []byte
	ErrorMessage string
	ProgressPct  int16
	EnqueuedAt   time.Time
	StartedAt    *time.Time
	CompletedAt  *time.Time
	LastPlayedAt *time.Time
}

// Thumbnail is a locally stored thumbnail for a media.
type Thumbnail struct {
	ID          uuid.UUID
	MediaID     uuid.UUID
	StoragePath string
	Width       int
	Height      int
	Bytes       int
	CreatedAt   time.Time
}
