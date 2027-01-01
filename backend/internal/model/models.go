package model

import "time"

// User represents platform administrators and business owners
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	Role         string    `json:"role"` // "admin", "business"`
	CreatedAt    time.Time `json:"created_at"`
}

// Business represents a business account
type Business struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Suspended bool      `json:"suspended"`
	CreatedAt time.Time `json:"created_at"`
}

// Plan represents a subscription plan
type Plan struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	MaxPhotos      int       `json:"max_photos"`
	MaxEvents      int       `json:"max_events"`
	PhotosPerGuest int       `json:"photos_per_guest"`
	MaxStorageMB   int       `json:"max_storage_mb"`
	Price          float64   `json:"price"`
	FeaturesJSON   string    `json:"features_json,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// Subscription tracks which plan a business is using
type Subscription struct {
	ID                 string    `json:"id"`
	BusinessID         string    `json:"business_id"`
	PlanID             string    `json:"plan_id"`
	Status             string    `json:"status"` // "active", "cancelled", "expired"`
	CurrentPeriodStart time.Time `json:"current_period_start"`
	CurrentPeriodEnd   time.Time `json:"current_period_end"`
	CreatedAt          time.Time `json:"created_at"`
}

// Event represents a photo-sharing event
type Event struct {
	ID              string    `json:"id"`
	BusinessID      string    `json:"business_id"`
	Name            string    `json:"name"`
	Slug            string    `json:"slug"`
	Description     string    `json:"description,omitempty"`
	ImmichAlbumID   string    `json:"immich_album_id,omitempty"`
	PhotoCount      int       `json:"photo_count"`
	StartDate       time.Time `json:"start_date"`
	EndDate         time.Time `json:"end_date"`
	Status          string    `json:"status"` // "active", "closed", "archived"`
	TotalPhotoLimit int       `json:"total_photo_limit"`
	GuestPhotoLimit int       `json:"guest_photo_limit"`
	AllowDownloads  bool      `json:"allow_downloads"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Guest represents an anonymous event participant
type Guest struct {
	ID         string    `json:"id"`
	EventID    string    `json:"event_id"`
	GuestToken string    `json:"guest_token,omitempty"`
	Name       string    `json:"name,omitempty"`
	PhotoCount int       `json:"photo_count"`
	CreatedAt  time.Time `json:"created_at"`
}

// Photo represents an uploaded photo
type Photo struct {
	ID               string    `json:"id"`
	EventID          string    `json:"event_id"`
	GuestID          string    `json:"guest_id"`
	StoragePath      string    `json:"-"`
	ThumbnailPath    string    `json:"-"`
	URL              string    `json:"url"`
	ThumbnailURL     string    `json:"thumbnail_url"`
	ImmichAssetID    string    `json:"immich_asset_id,omitempty"`
	OriginalFilename string    `json:"original_filename"`
	FileSizeBytes    int64     `json:"file_size_bytes"`
	MimeType         string    `json:"mime_type"`
	Width            int       `json:"width"`
	Height           int       `json:"height"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

// PhotoEvent is sent via SSE when a new photo is uploaded
type PhotoEvent struct {
	Type  string `json:"type"`
	Photo Photo  `json:"photo"`
}

// DashboardStats for business dashboard
type DashboardStats struct {
	TotalEvents     int               `json:"total_events"`
	ActiveEvents    int               `json:"active_events"`
	TotalPhotos     int               `json:"total_photos"`
	RemainingPhotos int               `json:"remaining_photos"`
	StorageUsedMB   float64           `json:"storage_used_mb"`
	TotalGuests     int               `json:"total_guests"`
	PhotosPerEvent  []EventPhotoCount `json:"photos_per_event"`
}

type EventPhotoCount struct {
	EventID    string `json:"event_id"`
	EventName  string `json:"event_name"`
	PhotoCount int    `json:"photo_count"`
	GuestCount int    `json:"guest_count"`
}

// AdminStats for admin dashboard
type AdminStats struct {
	TotalBusinesses int            `json:"total_businesses"`
	TotalEvents     int            `json:"total_events"`
	TotalPhotos     int            `json:"total_photos"`
	TotalStorageMB  float64        `json:"total_storage_mb"`
	ActivePlans     int            `json:"active_plans"`
	RecentUploads   []UploadTrend  `json:"recent_uploads,omitempty"`
	TopEvents       []EventSummary `json:"top_events,omitempty"`
}

type UploadTrend struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type EventSummary struct {
	EventID      string `json:"event_id"`
	EventName    string `json:"event_name"`
	PhotoCount   int    `json:"photo_count"`
	BusinessName string `json:"business_name"`
}
