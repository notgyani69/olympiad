package nexus

import (
	"errors"
	"testing"
	"time"
)

func TestOTPVerificationCreatesUserDeviceAndSession(t *testing.T) {
	now := fixedClock()
	service := NewService(NewMemoryStore(now), ServiceConfig{
		OTPValidity: 5 * time.Minute,
		TokenTTL:    15 * time.Minute,
	})

	result, err := service.RequestOTP("+15551234567")
	if err != nil {
		t.Fatalf("request otp: %v", err)
	}
	if result.Delivery != "sms" {
		t.Fatalf("delivery = %q, want sms", result.Delivery)
	}

	code, ok := service.LastOTP("+15551234567")
	if !ok {
		t.Fatal("expected generated otp")
	}

	auth, err := service.VerifyOTP("+15551234567", code, "android")
	if err != nil {
		t.Fatalf("verify otp: %v", err)
	}
	if auth.User.UserID == "" || auth.Device.DeviceID == "" || auth.AccessToken == "" {
		t.Fatalf("expected user, device, and access token: %+v", auth)
	}
	if auth.Device.Platform != "ANDROID" {
		t.Fatalf("platform = %q, want ANDROID", auth.Device.Platform)
	}
	if auth.ExpiresAt.Sub(now()) != 15*time.Minute {
		t.Fatalf("token ttl = %s", auth.ExpiresAt.Sub(now()))
	}
}

func TestOTPValidationRejectsInvalidAndExpiredCodes(t *testing.T) {
	nowValue := time.Date(2026, 4, 27, 0, 0, 0, 0, time.UTC)
	now := func() time.Time { return nowValue }
	service := NewService(NewMemoryStore(now), ServiceConfig{OTPValidity: time.Minute})

	if _, err := service.RequestOTP("5551234567"); !errors.Is(err, ErrInvalidPhone) {
		t.Fatalf("err = %v, want ErrInvalidPhone", err)
	}

	if _, err := service.RequestOTP("+15551234567"); err != nil {
		t.Fatalf("request otp: %v", err)
	}
	nowValue = nowValue.Add(2 * time.Minute)
	code, _ := service.LastOTP("+15551234567")
	if _, err := service.VerifyOTP("+15551234567", code, "ios"); !errors.Is(err, ErrOTPExpired) {
		t.Fatalf("err = %v, want ErrOTPExpired", err)
	}
}

func TestMessagingStoresEncryptedPayloadAndStatus(t *testing.T) {
	service := testService()
	chat, err := service.CreateChat("group", "Ops", "usr_1", false)
	if err != nil {
		t.Fatalf("create chat: %v", err)
	}

	message, err := service.SendMessage(SendMessageRequest{
		ChatID:                   chat.ChatID,
		SenderID:                 "usr_1",
		MessageType:              "text",
		EncryptedBody:            "base64-ciphertext",
		DisappearingTimerSeconds: 30,
	})
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if message.Status != "SENT" || message.EncryptedBody != "base64-ciphertext" {
		t.Fatalf("message not stored as sent ciphertext: %+v", message)
	}
	if message.ExpiresAt.IsZero() {
		t.Fatal("expected disappearing message expiry")
	}

	updated, err := service.UpdateMessageStatus(message.MessageID, "read")
	if err != nil {
		t.Fatalf("update status: %v", err)
	}
	if updated.Status != "READ" {
		t.Fatalf("status = %q, want READ", updated.Status)
	}

	messages := service.Messages(chat.ChatID, 10)
	if len(messages) != 1 || messages[0].MessageID != message.MessageID {
		t.Fatalf("messages = %+v", messages)
	}
}

func TestMediaUploadAndConfirmation(t *testing.T) {
	service := testService()
	result, err := service.CreateMediaUpload(MediaUploadRequest{
		MediaType:         "image",
		MimeType:          "image/webp",
		FileSizeBytes:     204800,
		SHA256Hash:        "abc123",
		EncryptedMediaKey: "base64-key",
		Blurhash:          "LKO2",
		Width:             1080,
		Height:            1920,
	}, "usr_1")
	if err != nil {
		t.Fatalf("create media upload: %v", err)
	}
	if result.MediaID == "" || result.UploadURL == "" || result.ExpiresIn != 300 {
		t.Fatalf("unexpected upload result: %+v", result)
	}

	media, err := service.ConfirmMediaUpload(result.MediaID)
	if err != nil {
		t.Fatalf("confirm media upload: %v", err)
	}
	if !media.UploadConfirmed {
		t.Fatal("expected confirmed media")
	}
}

func TestProfileContactSyncKeyDistributionAndVault(t *testing.T) {
	now := fixedClock()
	store := NewMemoryStore(now)
	service := NewService(store, ServiceConfig{})
	user := store.UpsertUser(User{
		UserID:          "usr_1",
		PhoneNumber:     "+15551234567",
		DisplayName:     "Initial",
		IdentityKey:     "identity",
		VaultSecretHash: hashSecret("nexus1234"),
	})
	store.SaveDevice(Device{
		DeviceID:      "dev_1",
		UserID:        user.UserID,
		DeviceType:    "PRIMARY",
		Platform:      "WEB",
		IdentityKey:   "identity",
		SignedPreKey:  SignedKey{KeyID: 42, PublicKey: "spk", Signature: "sig"},
		OneTimePreKey: OneTimeKey{KeyID: 7, PublicKey: "opk"},
		LinkedAt:      now(),
		LastActive:    now(),
		IsActive:      true,
	})

	profile, err := service.UpdateProfile(user.UserID, "Alex Chen", "Available", "med_1")
	if err != nil {
		t.Fatalf("update profile: %v", err)
	}
	if profile.DisplayName != "Alex Chen" || profile.AvatarURL == "" {
		t.Fatalf("profile = %+v", profile)
	}

	contacts := service.SyncContacts([]string{HashPhone("+15551234567"), HashPhone("+19999999999")})
	if len(contacts) != 1 || contacts[0].UserID != user.UserID {
		t.Fatalf("contacts = %+v", contacts)
	}

	bundle, err := service.PreKeyBundle(user.UserID)
	if err != nil {
		t.Fatalf("prekey bundle: %v", err)
	}
	if bundle.OneTimePreKey == nil || bundle.OneTimePreKey.KeyID != 7 {
		t.Fatalf("bundle = %+v", bundle)
	}
	secondBundle, err := service.PreKeyBundle(user.UserID)
	if err != nil {
		t.Fatalf("second prekey bundle: %v", err)
	}
	if secondBundle.OneTimePreKey != nil {
		t.Fatalf("expected consumed one-time prekey, got %+v", secondBundle.OneTimePreKey)
	}

	if _, err := service.CreateChat("direct", "Vault", user.UserID, true); err != nil {
		t.Fatalf("create locked chat: %v", err)
	}
	if _, err := service.UnlockVault(user.UserID, "wrong"); !errors.Is(err, ErrInvalidVaultSecret) {
		t.Fatalf("err = %v, want ErrInvalidVaultSecret", err)
	}
	chats, err := service.UnlockVault(user.UserID, "nexus1234")
	if err != nil {
		t.Fatalf("unlock vault: %v", err)
	}
	if len(chats) != 1 || !chats[0].IsLocked {
		t.Fatalf("locked chats = %+v", chats)
	}
}

func testService() *Service {
	return NewService(NewMemoryStore(fixedClock()), ServiceConfig{})
}

func fixedClock() func() time.Time {
	now := time.Date(2026, 4, 27, 12, 0, 0, 0, time.UTC)
	return func() time.Time { return now }
}
