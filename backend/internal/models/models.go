package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Roles
const (
	RoleAdmin       = "admin"
	RoleCoordinator = "coordinator"
	RoleSubstitute  = "substitute"
	RoleCommonUser  = "common_user"
)

// Event Statuses
const (
	EventStatusDraft               = "draft"
	EventStatusPendingApproval     = "pending_approval"
	EventStatusApproved            = "approved"
	EventStatusRejected            = "rejected"
	EventStatusCorrectionRequested = "correction_requested"
	EventStatusCancelled           = "cancelled"
)

// Reservation Statuses
const (
	ReservationConfirmed       = "confirmed"
	ReservationPendingApproval = "pending_approval"
	ReservationRejected        = "rejected"
	ReservationCancelled       = "cancelled"
)

// Waitlist Statuses
const (
	WaitlistWaiting   = "waiting"
	WaitlistNotified  = "notified"
	WaitlistAccepted  = "accepted"
	WaitlistExpired   = "expired"
	WaitlistCancelled = "cancelled"
)

// Parish represents the root parish entity
type Parish struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	PastorName    string    `json:"pastor_name"`
	Address       string    `json:"address"`
	City          string    `json:"city"`
	State         string    `json:"state"`
	ZipCode       string    `json:"zip_code"`
	Phone         string    `json:"phone,omitempty"`
	Email         string    `json:"email,omitempty"`
	Description   string    `json:"description,omitempty"`
	Website       string    `json:"website,omitempty"`
	Instagram     string    `json:"instagram,omitempty"`
	Facebook      string    `json:"facebook,omitempty"`
	Latitude      *float64  `json:"latitude,omitempty"`
	Longitude     *float64  `json:"longitude,omitempty"`
	GoogleMapsURL string    `json:"google_maps_url,omitempty"`
	MainPhotoURL  string    `json:"main_photo_url,omitempty"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Community represents a community/church under the parish
type Community struct {
	ID            uuid.UUID `json:"id"`
	ParishID      uuid.UUID `json:"parish_id"`
	Name          string    `json:"name"`
	PatronSaint   string    `json:"patron_saint"`
	Address       string    `json:"address"`
	Phone         string    `json:"phone,omitempty"`
	Email         string    `json:"email,omitempty"`
	Description   string    `json:"description,omitempty"`
	Instagram     string    `json:"instagram,omitempty"`
	Facebook      string    `json:"facebook,omitempty"`
	Latitude      *float64  `json:"latitude,omitempty"`
	Longitude     *float64  `json:"longitude,omitempty"`
	GoogleMapsURL string    `json:"google_maps_url,omitempty"`
	MainPhotoURL  string    `json:"main_photo_url,omitempty"`
	Status        string    `json:"status"` // active, inactive
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Person represents a unique individual (LGPD compliant central registry)
type Person struct {
	ID              uuid.UUID `json:"id"`
	FullName        string    `json:"full_name"`
	BirthDate       *string   `json:"birth_date,omitempty"` // YYYY-MM-DD
	Gender          string    `json:"gender,omitempty"`
	ProfilePhotoURL string    `json:"profile_photo_url,omitempty"` // At most one
	Status          string    `json:"status"`                      // active, inactive
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// User represents an authentication account
type User struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	PersonID    *uuid.UUID `json:"person_id,omitempty"`
	GoogleID    *string    `json:"google_id,omitempty"`
	AvatarURL   string     `json:"avatar_url,omitempty"`
	Role        string     `json:"role"` // admin, coordinator, substitute, common_user
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Pastoral represents a ministry / group
type Pastoral struct {
	ID                  uuid.UUID   `json:"id"`
	Name                string      `json:"name"`
	Description         string      `json:"description,omitempty"`
	CoordinatorPersonID *uuid.UUID  `json:"coordinator_person_id,omitempty"`
	SubstitutePersonID  *uuid.UUID  `json:"substitute_person_id,omitempty"`
	CoordinatorName     string      `json:"coordinator_name,omitempty"`
	SubstituteName      string      `json:"substitute_name,omitempty"`
	MainPhotoURL        string      `json:"main_photo_url,omitempty"`
	Status              string      `json:"status"`
	CommunityIDs        []uuid.UUID `json:"community_ids,omitempty"`
	MemberCount         int         `json:"member_count,omitempty"`
	CreatedAt           time.Time   `json:"created_at"`
	UpdatedAt           time.Time   `json:"updated_at"`
}

// PastoralMember represents membership history
type PastoralMember struct {
	ID         uuid.UUID  `json:"id"`
	PastoralID uuid.UUID  `json:"pastoral_id"`
	PersonID   uuid.UUID  `json:"person_id"`
	PersonName string     `json:"person_name,omitempty"`
	Role       string     `json:"role"` // member, coordinator, substitute
	JoinedAt   time.Time  `json:"joined_at"`
	LeftAt     *time.Time `json:"left_at,omitempty"`
	Status     string     `json:"status"`
	Notes      string     `json:"notes,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// EventType categorizes events and governs approval requirements
type EventType struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Description      string    `json:"description,omitempty"`
	RequiresApproval bool      `json:"requires_approval"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Space represents a reservable or parish-exclusive physical area
type Space struct {
	ID                uuid.UUID `json:"id"`
	CommunityID       uuid.UUID `json:"community_id"`
	CommunityName     string    `json:"community_name,omitempty"`
	Name              string    `json:"name"`
	Description       string    `json:"description,omitempty"`
	Capacity          int       `json:"capacity"`
	MainPhotoURL      string    `json:"main_photo_url,omitempty"`
	AllowsReservation bool      `json:"allows_reservation"`
	AllowsWaitlist    bool      `json:"allows_waitlist"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Event represents a parish event
type Event struct {
	ID                     uuid.UUID       `json:"id"`
	Title                  string          `json:"title"`
	Description            string          `json:"description,omitempty"`
	EventTypeID            uuid.UUID       `json:"event_type_id"`
	EventTypeName          string          `json:"event_type_name,omitempty"`
	EventTypeRequiresAppr  bool            `json:"event_type_requires_approval"`
	CommunityID            uuid.UUID       `json:"community_id"`
	CommunityName          string          `json:"community_name,omitempty"`
	OrganizingPastoralID   *uuid.UUID      `json:"organizing_pastoral_id,omitempty"`
	OrganizingPastoralName string          `json:"organizing_pastoral_name,omitempty"`
	StartDate              time.Time       `json:"start_date"`
	EndDate                time.Time       `json:"end_date"`
	Address                string          `json:"address,omitempty"`
	LocationDetails        string          `json:"location_details,omitempty"`
	MainPosterURL          string          `json:"main_poster_url,omitempty"`
	InstagramURL           string          `json:"instagram_url,omitempty"`
	FacebookURL            string          `json:"facebook_url,omitempty"`
	CreatedByUserID        *uuid.UUID      `json:"created_by_user_id,omitempty"`
	CreatedByUserName      string          `json:"created_by_user_name,omitempty"`
	Status                 string          `json:"status"`
	IsPublic               bool            `json:"is_public"`
	RecurrenceID           *uuid.UUID      `json:"recurrence_id,omitempty"`
	PreviousVersionData    json.RawMessage `json:"previous_version_data,omitempty"`
	CollaboratingIDs       []uuid.UUID     `json:"collaborating_pastoral_ids,omitempty"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

// EventApproval represents an approval action by a pastor/admin
type EventApproval struct {
	ID               uuid.UUID `json:"id"`
	EventID          uuid.UUID `json:"event_id"`
	ReviewedByUserID uuid.UUID `json:"reviewed_by_user_id"`
	ReviewerName     string    `json:"reviewer_name,omitempty"`
	Status           string    `json:"status"` // approved, rejected, correction_requested
	Notes            string    `json:"notes,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// SpaceReservation represents a reserved space slot
type SpaceReservation struct {
	ID                uuid.UUID  `json:"id"`
	SpaceID           uuid.UUID  `json:"space_id"`
	SpaceName         string     `json:"space_name,omitempty"`
	StartTime         time.Time  `json:"start_time"`
	EndTime           time.Time  `json:"end_time"`
	RequestedByUserID uuid.UUID  `json:"requested_by_user_id"`
	RequesterName     string     `json:"requester_name,omitempty"`
	PastoralID        *uuid.UUID `json:"pastoral_id,omitempty"`
	PastoralName      string     `json:"pastoral_name,omitempty"`
	Purpose           string     `json:"purpose"`
	EventID           *uuid.UUID `json:"event_id,omitempty"`
	EventTitle        string     `json:"event_title,omitempty"`
	Status            string     `json:"status"` // confirmed, pending_approval, rejected, cancelled
	RejectionReason   string     `json:"rejection_reason,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// SpaceWaitlist represents a waitlist queue position for a busy space
type SpaceWaitlist struct {
	ID                uuid.UUID  `json:"id"`
	SpaceID           uuid.UUID  `json:"space_id"`
	SpaceName         string     `json:"space_name,omitempty"`
	StartTime         time.Time  `json:"start_time"`
	EndTime           time.Time  `json:"end_time"`
	RequestedByUserID uuid.UUID  `json:"requested_by_user_id"`
	RequesterName     string     `json:"requester_name,omitempty"`
	PastoralID        *uuid.UUID `json:"pastoral_id,omitempty"`
	Purpose           string     `json:"purpose"`
	EventID           *uuid.UUID `json:"event_id,omitempty"`
	Status            string     `json:"status"` // waiting, notified, accepted, expired, cancelled
	NotifiedAt        *time.Time `json:"notified_at,omitempty"`
	ExpiresAt         *time.Time `json:"expires_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// Image represents a gallery photo
type Image struct {
	ID           uuid.UUID `json:"id"`
	EntityType   string    `json:"entity_type"` // parish, community, pastoral, event, space
	EntityID     uuid.UUID `json:"entity_id"`
	FilePath     string    `json:"file_path"`
	FileName     string    `json:"file_name"`
	FileSize     int64     `json:"file_size"`
	MimeType     string    `json:"mime_type"`
	DisplayOrder int       `json:"display_order"`
	IsMain       bool      `json:"is_main"`
	CreatedAt    time.Time `json:"created_at"`
}

// SocialAccount represents a Facebook/Instagram connection
type SocialAccount struct {
	ID           uuid.UUID `json:"id"`
	EntityType   string    `json:"entity_type"` // parish, community
	EntityID     uuid.UUID `json:"entity_id"`
	Platform     string    `json:"platform"` // instagram, facebook
	AccountName  string    `json:"account_name"`
	PageIDOrIGID string    `json:"page_id_or_ig_id"`
	AccessToken  string    `json:"-"` // Never expose token in JSON
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SocialPublication tracks Meta API posting attempts
type SocialPublication struct {
	ID                uuid.UUID  `json:"id"`
	EventID           uuid.UUID  `json:"event_id"`
	SocialAccountID   uuid.UUID  `json:"social_account_id"`
	Platform          string     `json:"platform"`
	PostID            string     `json:"post_id,omitempty"`
	PostURL           string     `json:"post_url,omitempty"`
	Status            string     `json:"status"` // pending, published, failed
	ErrorMessage      string     `json:"error_message,omitempty"`
	PublishedByUserID uuid.UUID  `json:"published_by_user_id"`
	PublishedAt       *time.Time `json:"published_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

// SystemSetting holds global configuration
type SystemSetting struct {
	Key             string          `json:"key"`
	Value           json.RawMessage `json:"value"`
	Description     string          `json:"description,omitempty"`
	UpdatedAt       time.Time       `json:"updated_at"`
	UpdatedByUserID *uuid.UUID      `json:"updated_by_user_id,omitempty"`
}

// AuditLog represents an immutable audit record
type AuditLog struct {
	ID         uuid.UUID       `json:"id"`
	UserID     *uuid.UUID      `json:"user_id,omitempty"`
	UserEmail  string          `json:"user_email,omitempty"`
	Action     string          `json:"action"`
	EntityName string          `json:"entity_name"`
	EntityID   string          `json:"entity_id,omitempty"`
	OldValues  json.RawMessage `json:"old_values,omitempty"`
	NewValues  json.RawMessage `json:"new_values,omitempty"`
	IPAddress  string          `json:"ip_address,omitempty"`
	UserAgent  string          `json:"user_agent,omitempty"`
	Result     string          `json:"result"`
	Details    string          `json:"details,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}
