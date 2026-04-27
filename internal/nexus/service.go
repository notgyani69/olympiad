package nexus

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInvalidPhone       = errors.New("phone number must be E.164 formatted")
	ErrOTPExpired         = errors.New("otp expired")
	ErrInvalidOTP         = errors.New("invalid otp")
	ErrTooManyOTPAttempts = errors.New("too many otp attempts")
	ErrInvalidVaultSecret = errors.New("invalid vault secret")
	ErrLockedChat         = errors.New("chat is locked")
)

type ServiceConfig struct {
	OTPValidity time.Duration
	TokenTTL    time.Duration
}

type Service struct {
	store *MemoryStore
	cfg   ServiceConfig
}

type OTPRequestResult struct {
	PhoneNumber string    `json:"phone_number"`
	ExpiresAt   time.Time `json:"expires_at"`
	Delivery    string    `json:"delivery"`
}

type AuthResult struct {
	User         User      `json:"user"`
	Device       Device    `json:"device"`
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type PreKeyBundle struct {
	UserID        string      `json:"user_id"`
	DeviceID      string      `json:"device_id"`
	IdentityKey   string      `json:"identity_key"`
	SignedPreKey  SignedKey   `json:"signed_prekey"`
	OneTimePreKey *OneTimeKey `json:"one_time_prekey"`
}

func NewService(store *MemoryStore, cfg ServiceConfig) *Service {
	if cfg.OTPValidity == 0 {
		cfg.OTPValidity = 5 * time.Minute
	}
	if cfg.TokenTTL == 0 {
		cfg.TokenTTL = 15 * time.Minute
	}
	return &Service{store: store, cfg: cfg}
}

func (s *Service) RequestOTP(phoneNumber string) (OTPRequestResult, error) {
	phoneNumber = strings.TrimSpace(phoneNumber)
	if !isE164(phoneNumber) {
		return OTPRequestResult{}, ErrInvalidPhone
	}

	code, err := numericCode(6)
	if err != nil {
		return OTPRequestResult{}, err
	}
	expiresAt := s.store.now().Add(s.cfg.OTPValidity)
	s.store.SaveOTP(OTPChallenge{
		PhoneNumber: phoneNumber,
		Code:        code,
		ExpiresAt:   expiresAt,
	})
	return OTPRequestResult{
		PhoneNumber: phoneNumber,
		ExpiresAt:   expiresAt,
		Delivery:    "sms",
	}, nil
}

func (s *Service) VerifyOTP(phoneNumber, code, platform string) (AuthResult, error) {
	challenge, ok := s.store.OTP(phoneNumber)
	if !ok {
		return AuthResult{}, ErrInvalidOTP
	}
	if challenge.ExpiresAt.Before(s.store.now()) {
		s.store.DeleteOTP(phoneNumber)
		return AuthResult{}, ErrOTPExpired
	}
	if challenge.Attempts >= 3 {
		return AuthResult{}, ErrTooManyOTPAttempts
	}
	if challenge.Code != code {
		challenge.Attempts++
		s.store.SaveOTP(challenge)
		return AuthResult{}, ErrInvalidOTP
	}
	s.store.DeleteOTP(phoneNumber)

	user, ok := s.store.UserByPhone(phoneNumber)
	if !ok {
		user = User{
			UserID:          NewID("usr"),
			PhoneNumber:     phoneNumber,
			DisplayName:     "Nexus User",
			About:           "Available",
			IdentityKey:     randomPublicKey("ik"),
			VaultSecretHash: hashSecret("nexus1234"),
		}
	}
	user = s.store.UpsertUser(user)

	device := Device{
		DeviceID:      NewID("dev"),
		UserID:        user.UserID,
		DeviceType:    "PRIMARY",
		Platform:      normalizedPlatform(platform),
		IdentityKey:   user.IdentityKey,
		SignedPreKey:  SignedKey{KeyID: 1, PublicKey: randomPublicKey("spk"), Signature: randomPublicKey("sig")},
		OneTimePreKey: OneTimeKey{KeyID: 1, PublicKey: randomPublicKey("opk")},
		LinkedAt:      s.store.now(),
		LastActive:    s.store.now(),
		IsActive:      true,
	}
	device = s.store.SaveDevice(device)

	accessToken := token("access")
	session := s.store.SaveSession(Session{
		AccessToken:  accessToken,
		RefreshToken: token("refresh"),
		UserID:       user.UserID,
		DeviceID:     device.DeviceID,
		ExpiresAt:    s.store.now().Add(s.cfg.TokenTTL),
	})

	return AuthResult{
		User:         user,
		Device:       device,
		AccessToken:  session.AccessToken,
		RefreshToken: session.RefreshToken,
		ExpiresAt:    session.ExpiresAt,
	}, nil
}

func (s *Service) LastOTP(phoneNumber string) (string, bool) {
	challenge, ok := s.store.OTP(phoneNumber)
	return challenge.Code, ok
}

func (s *Service) UpdateProfile(userID, displayName, about, avatarMediaID string) (User, error) {
	user, ok := s.store.UserByID(userID)
	if !ok {
		return User{}, ErrNotFound
	}
	if strings.TrimSpace(displayName) != "" {
		user.DisplayName = strings.TrimSpace(displayName)
	}
	user.About = strings.TrimSpace(about)
	user.AvatarMediaID = strings.TrimSpace(avatarMediaID)
	if user.AvatarMediaID != "" {
		user.AvatarURL = fmt.Sprintf("https://cdn.nexus.local/media/%s", user.AvatarMediaID)
	}
	return s.store.UpsertUser(user), nil
}

func (s *Service) Profile(userID string) (User, error) {
	user, ok := s.store.UserByID(userID)
	if !ok {
		return User{}, ErrNotFound
	}
	return user, nil
}

func (s *Service) SyncContacts(hashes []string) []User {
	users := make([]User, 0)
	for _, hash := range hashes {
		if user, ok := s.store.UserByPhoneHash(hash); ok {
			users = append(users, user)
		}
	}
	return users
}

func (s *Service) CreateChat(chatType, name, createdBy string, locked bool) (Chat, error) {
	if chatType == "" {
		chatType = "direct"
	}
	chat := Chat{
		ChatID:     NewID("cht"),
		ChatType:   chatType,
		Name:       strings.TrimSpace(name),
		CreatedBy:  createdBy,
		MaxMembers: 1024,
		IsLocked:   locked,
		CreatedAt:  s.store.now(),
	}
	return s.store.SaveChat(chat), nil
}

func (s *Service) SendMessage(req SendMessageRequest) (Message, error) {
	if req.ChatID == "" {
		chat, err := s.CreateChat("direct", "", req.SenderID, false)
		if err != nil {
			return Message{}, err
		}
		req.ChatID = chat.ChatID
	} else if _, ok := s.store.Chat(req.ChatID); !ok {
		return Message{}, ErrNotFound
	}
	messageType := strings.TrimSpace(req.MessageType)
	if messageType == "" {
		messageType = "text"
	}
	message := Message{
		MessageID:       NewID("msg"),
		ChatID:          req.ChatID,
		SenderID:        req.SenderID,
		MessageType:     messageType,
		EncryptedBody:   req.EncryptedBody,
		ReplyToID:       req.ReplyToID,
		ForwardedFromID: req.ForwardedFromID,
		MediaID:         req.MediaID,
		Status:          "SENT",
		CreatedAt:       s.store.now(),
	}
	if req.DisappearingTimerSeconds > 0 {
		message.ExpiresAt = s.store.now().Add(time.Duration(req.DisappearingTimerSeconds) * time.Second)
	}
	return s.store.SaveMessage(message), nil
}

func (s *Service) Messages(chatID string, limit int) []Message {
	return s.store.MessagesForChat(chatID, limit)
}

func (s *Service) UpdateMessageStatus(messageID, status string) (Message, error) {
	message, ok := s.store.Message(messageID)
	if !ok {
		return Message{}, ErrNotFound
	}
	status = strings.ToUpper(strings.TrimSpace(status))
	switch status {
	case "SENT", "DELIVERED", "READ", "FAILED":
		message.Status = status
	default:
		return Message{}, errors.New("unsupported message status")
	}
	return s.store.SaveMessage(message), nil
}

func (s *Service) CreateMediaUpload(req MediaUploadRequest, uploaderID string) (MediaUploadResult, error) {
	mediaID := NewID("med")
	storageKey := fmt.Sprintf("media/%s/%s.bin", uploaderID, mediaID)
	media := Media{
		MediaID:       mediaID,
		UploaderID:    uploaderID,
		MediaType:     req.MediaType,
		MimeType:      req.MimeType,
		StorageKey:    storageKey,
		FileSizeBytes: req.FileSizeBytes,
		Width:         req.Width,
		Height:        req.Height,
		DurationMS:    req.DurationMS,
		WaveformData:  req.WaveformData,
		Blurhash:      req.Blurhash,
		EncryptedKey:  req.EncryptedMediaKey,
		SHA256Hash:    req.SHA256Hash,
		UploadedAt:    s.store.now(),
	}
	s.store.SaveMedia(media)
	return MediaUploadResult{
		MediaID:       mediaID,
		UploadURL:     fmt.Sprintf("https://r2.nexus.local/%s?signature=dev", storageKey),
		UploadHeaders: map[string]string{"Content-Type": "application/octet-stream"},
		ExpiresIn:     300,
	}, nil
}

func (s *Service) ConfirmMediaUpload(mediaID string) (Media, error) {
	media, ok := s.store.Media(mediaID)
	if !ok {
		return Media{}, ErrNotFound
	}
	media.UploadConfirmed = true
	return s.store.SaveMedia(media), nil
}

func (s *Service) PreKeyBundle(userID string) (PreKeyBundle, error) {
	devices := s.store.DevicesForUser(userID)
	if len(devices) == 0 {
		return PreKeyBundle{}, ErrNotFound
	}
	device := devices[0]
	var oneTimeKey *OneTimeKey
	if key, ok := s.store.ConsumeOneTimePreKey(device.DeviceID); ok {
		oneTimeKey = &key
	}
	return PreKeyBundle{
		UserID:        userID,
		DeviceID:      device.DeviceID,
		IdentityKey:   device.IdentityKey,
		SignedPreKey:  device.SignedPreKey,
		OneTimePreKey: oneTimeKey,
	}, nil
}

func (s *Service) UnlockVault(userID, secret string) ([]Chat, error) {
	user, ok := s.store.UserByID(userID)
	if !ok {
		return nil, ErrNotFound
	}
	if user.VaultSecretHash != hashSecret(secret) {
		return nil, ErrInvalidVaultSecret
	}

	chats := make([]Chat, 0)
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	for _, chat := range s.store.chatsByID {
		if chat.CreatedBy == userID && chat.IsLocked {
			chats = append(chats, chat)
		}
	}
	sortChats(chats)
	return chats, nil
}

type SendMessageRequest struct {
	ChatID                   string `json:"chat_id"`
	SenderID                 string `json:"sender_id"`
	MessageType              string `json:"message_type"`
	EncryptedBody            string `json:"encrypted_body"`
	ReplyToID                string `json:"reply_to_id"`
	ForwardedFromID          string `json:"forwarded_from_id"`
	MediaID                  string `json:"media_id"`
	DisappearingTimerSeconds int    `json:"disappearing_timer_seconds"`
}

type MediaUploadRequest struct {
	MediaType         string    `json:"media_type"`
	MimeType          string    `json:"mime_type"`
	FileSizeBytes     int64     `json:"file_size_bytes"`
	SHA256Hash        string    `json:"sha256_hash"`
	EncryptedMediaKey string    `json:"encrypted_media_key"`
	Blurhash          string    `json:"blurhash"`
	Width             int       `json:"width"`
	Height            int       `json:"height"`
	DurationMS        int       `json:"duration_ms"`
	WaveformData      []float64 `json:"waveform_data"`
}

type MediaUploadResult struct {
	MediaID       string            `json:"media_id"`
	UploadURL     string            `json:"upload_url"`
	UploadHeaders map[string]string `json:"upload_headers"`
	ExpiresIn     int               `json:"expires_in"`
}

func HashPhone(phoneNumber string) string {
	sum := sha256.Sum256([]byte(phoneNumber))
	return hex.EncodeToString(sum[:])
}

func NewID(prefix string) string {
	return prefix + "_" + randomURLToken(16)
}

func isE164(phoneNumber string) bool {
	ok, _ := regexp.MatchString(`^\+[1-9]\d{7,14}$`, phoneNumber)
	return ok
}

func normalizedPlatform(platform string) string {
	platform = strings.ToUpper(strings.TrimSpace(platform))
	switch platform {
	case "IOS", "ANDROID", "WEB", "DESKTOP":
		return platform
	default:
		return "WEB"
	}
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte("nexus-vault:" + secret))
	return hex.EncodeToString(sum[:])
}

func randomPublicKey(prefix string) string {
	return prefix + "_" + randomURLToken(32)
}

func token(prefix string) string {
	return prefix + "_" + randomURLToken(32)
}

func randomURLToken(size int) string {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

func numericCode(length int) (string, error) {
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, v := range buf {
		b.WriteString(strconv.Itoa(int(v) % 10))
	}
	return b.String(), nil
}

func sortChats(chats []Chat) {
	for i := 0; i < len(chats)-1; i++ {
		for j := i + 1; j < len(chats); j++ {
			if chats[j].CreatedAt.Before(chats[i].CreatedAt) {
				chats[i], chats[j] = chats[j], chats[i]
			}
		}
	}
}
