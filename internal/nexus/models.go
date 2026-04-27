package nexus

import "time"

type User struct {
	UserID          string    `json:"user_id"`
	PhoneNumber     string    `json:"phone_number,omitempty"`
	DisplayName     string    `json:"display_name"`
	About           string    `json:"about"`
	AvatarMediaID   string    `json:"avatar_media_id,omitempty"`
	AvatarURL       string    `json:"avatar_url,omitempty"`
	IdentityKey     string    `json:"identity_key"`
	VaultSecretHash string    `json:"-"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Device struct {
	DeviceID      string     `json:"device_id"`
	UserID        string     `json:"user_id"`
	DeviceType    string     `json:"device_type"`
	Platform      string     `json:"platform"`
	IdentityKey   string     `json:"identity_key"`
	SignedPreKey  SignedKey  `json:"signed_prekey"`
	OneTimePreKey OneTimeKey `json:"one_time_prekey"`
	LinkedAt      time.Time  `json:"linked_at"`
	LastActive    time.Time  `json:"last_active"`
	IsActive      bool       `json:"is_active"`
}

type SignedKey struct {
	KeyID     int    `json:"key_id"`
	PublicKey string `json:"public_key"`
	Signature string `json:"signature"`
}

type OneTimeKey struct {
	KeyID     int    `json:"key_id"`
	PublicKey string `json:"public_key"`
	Consumed  bool   `json:"-"`
}

type Chat struct {
	ChatID            string    `json:"chat_id"`
	ChatType          string    `json:"chat_type"`
	Name              string    `json:"name,omitempty"`
	CreatedBy         string    `json:"created_by"`
	MaxMembers        int       `json:"max_members"`
	IsLocked          bool      `json:"is_locked"`
	DisappearingTimer int       `json:"disappearing_timer,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type Message struct {
	MessageID       string    `json:"message_id"`
	ChatID          string    `json:"chat_id"`
	SenderID        string    `json:"sender_id"`
	MessageType     string    `json:"message_type"`
	EncryptedBody   string    `json:"encrypted_body"`
	ReplyToID       string    `json:"reply_to_id,omitempty"`
	ForwardedFromID string    `json:"forwarded_from_id,omitempty"`
	MediaID         string    `json:"media_id,omitempty"`
	Status          string    `json:"status"`
	ExpiresAt       time.Time `json:"expires_at,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	DeletedAt       time.Time `json:"deleted_at,omitempty"`
}

type Media struct {
	MediaID         string    `json:"media_id"`
	UploaderID      string    `json:"uploader_id"`
	MediaType       string    `json:"media_type"`
	MimeType        string    `json:"mime_type"`
	StorageKey      string    `json:"storage_key"`
	FileSizeBytes   int64     `json:"file_size_bytes"`
	Width           int       `json:"width,omitempty"`
	Height          int       `json:"height,omitempty"`
	DurationMS      int       `json:"duration_ms,omitempty"`
	WaveformData    []float64 `json:"waveform_data,omitempty"`
	Blurhash        string    `json:"blurhash,omitempty"`
	EncryptedKey    string    `json:"encrypted_media_key"`
	SHA256Hash      string    `json:"sha256_hash"`
	UploadedAt      time.Time `json:"uploaded_at"`
	UploadConfirmed bool      `json:"upload_confirmed"`
}

type Session struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	UserID       string    `json:"user_id"`
	DeviceID     string    `json:"device_id"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type OTPChallenge struct {
	PhoneNumber string
	Code        string
	ExpiresAt   time.Time
	Attempts    int
}
