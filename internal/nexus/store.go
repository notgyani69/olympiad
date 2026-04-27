package nexus

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

type MemoryStore struct {
	mu sync.RWMutex

	now func() time.Time

	usersByID    map[string]User
	usersByPhone map[string]string
	usersByHash  map[string]string
	devicesByID  map[string]Device
	otpsByPhone  map[string]OTPChallenge
	sessions     map[string]Session
	chatsByID    map[string]Chat
	messagesByID map[string]Message
	mediaByID    map[string]Media
}

func NewMemoryStore(now func() time.Time) *MemoryStore {
	if now == nil {
		now = time.Now
	}

	return &MemoryStore{
		now:          now,
		usersByID:    make(map[string]User),
		usersByPhone: make(map[string]string),
		usersByHash:  make(map[string]string),
		devicesByID:  make(map[string]Device),
		otpsByPhone:  make(map[string]OTPChallenge),
		sessions:     make(map[string]Session),
		chatsByID:    make(map[string]Chat),
		messagesByID: make(map[string]Message),
		mediaByID:    make(map[string]Media),
	}
}

func (s *MemoryStore) SaveOTP(challenge OTPChallenge) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.otpsByPhone[challenge.PhoneNumber] = challenge
}

func (s *MemoryStore) OTP(phoneNumber string) (OTPChallenge, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	challenge, ok := s.otpsByPhone[phoneNumber]
	return challenge, ok
}

func (s *MemoryStore) DeleteOTP(phoneNumber string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.otpsByPhone, phoneNumber)
}

func (s *MemoryStore) UpsertUser(user User) User {
	s.mu.Lock()
	defer s.mu.Unlock()

	if user.CreatedAt.IsZero() {
		user.CreatedAt = s.now()
	}
	user.UpdatedAt = s.now()
	s.usersByID[user.UserID] = user
	if user.PhoneNumber != "" {
		s.usersByPhone[user.PhoneNumber] = user.UserID
		s.usersByHash[HashPhone(user.PhoneNumber)] = user.UserID
	}
	return user
}

func (s *MemoryStore) UserByPhone(phoneNumber string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	userID, ok := s.usersByPhone[phoneNumber]
	if !ok {
		return User{}, false
	}
	user, ok := s.usersByID[userID]
	return user, ok
}

func (s *MemoryStore) UserByID(userID string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.usersByID[userID]
	return user, ok
}

func (s *MemoryStore) UserByPhoneHash(hash string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	userID, ok := s.usersByHash[hash]
	if !ok {
		return User{}, false
	}
	user, ok := s.usersByID[userID]
	return user, ok
}

func (s *MemoryStore) SaveDevice(device Device) Device {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.devicesByID[device.DeviceID] = device
	return device
}

func (s *MemoryStore) DevicesForUser(userID string) []Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	devices := make([]Device, 0)
	for _, device := range s.devicesByID {
		if device.UserID == userID && device.IsActive {
			devices = append(devices, device)
		}
	}
	sort.Slice(devices, func(i, j int) bool {
		return devices[i].LinkedAt.Before(devices[j].LinkedAt)
	})
	return devices
}

func (s *MemoryStore) ConsumeOneTimePreKey(deviceID string) (OneTimeKey, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	device, ok := s.devicesByID[deviceID]
	if !ok || device.OneTimePreKey.Consumed {
		return OneTimeKey{}, false
	}
	key := device.OneTimePreKey
	device.OneTimePreKey.Consumed = true
	s.devicesByID[deviceID] = device
	return key, true
}

func (s *MemoryStore) SaveSession(session Session) Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.AccessToken] = session
	return session
}

func (s *MemoryStore) SaveChat(chat Chat) Chat {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chatsByID[chat.ChatID] = chat
	return chat
}

func (s *MemoryStore) Chat(chatID string) (Chat, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	chat, ok := s.chatsByID[chatID]
	return chat, ok
}

func (s *MemoryStore) SaveMessage(message Message) Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messagesByID[message.MessageID] = message
	return message
}

func (s *MemoryStore) Message(messageID string) (Message, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	message, ok := s.messagesByID[messageID]
	return message, ok
}

func (s *MemoryStore) MessagesForChat(chatID string, limit int) []Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	messages := make([]Message, 0)
	for _, message := range s.messagesByID {
		if message.ChatID == chatID && message.DeletedAt.IsZero() {
			messages = append(messages, message)
		}
	}
	sort.Slice(messages, func(i, j int) bool {
		return messages[i].CreatedAt.Before(messages[j].CreatedAt)
	})
	if limit > 0 && len(messages) > limit {
		return messages[len(messages)-limit:]
	}
	return messages
}

func (s *MemoryStore) SaveMedia(media Media) Media {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mediaByID[media.MediaID] = media
	return media
}

func (s *MemoryStore) Media(mediaID string) (Media, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	media, ok := s.mediaByID[mediaID]
	return media, ok
}
