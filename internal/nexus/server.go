package nexus

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type Server struct {
	service *Service
}

func NewServer(service *Service) *Server {
	return &Server{service: service}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.health)
	mux.HandleFunc("/auth/otp/request", s.requestOTP)
	mux.HandleFunc("/auth/otp/verify", s.verifyOTP)
	mux.HandleFunc("/chats", s.createChat)
	mux.HandleFunc("/chats/", s.chatSubroutes)
	mux.HandleFunc("/messages", s.sendMessage)
	mux.HandleFunc("/messages/", s.messageSubroutes)
	mux.HandleFunc("/media/upload-url", s.createMediaUpload)
	mux.HandleFunc("/media/confirm-upload", s.confirmMediaUpload)
	mux.HandleFunc("/users/me/profile", s.updateMyProfile)
	mux.HandleFunc("/users/sync-contacts", s.syncContacts)
	mux.HandleFunc("/users/", s.userSubroutes)
	mux.HandleFunc("/keys/", s.keySubroutes)
	mux.HandleFunc("/vault/unlock", s.unlockVault)
	return withJSON(mux)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "nexus-api"})
}

func (s *Server) requestOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req struct {
		PhoneNumber string `json:"phone_number"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	result, err := s.service.RequestOTP(req.PhoneNumber)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) verifyOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req struct {
		PhoneNumber string `json:"phone_number"`
		Code        string `json:"code"`
		Platform    string `json:"platform"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	result, err := s.service.VerifyOTP(req.PhoneNumber, req.Code, req.Platform)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req struct {
		ChatType  string `json:"chat_type"`
		Name      string `json:"name"`
		CreatedBy string `json:"created_by"`
		IsLocked  bool   `json:"is_locked"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	chat, err := s.service.CreateChat(req.ChatType, req.Name, req.CreatedBy, req.IsLocked)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, chat)
}

func (s *Server) chatSubroutes(w http.ResponseWriter, r *http.Request) {
	if !strings.HasSuffix(r.URL.Path, "/messages") || r.Method != http.MethodGet {
		writeNotFound(w)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 {
		writeNotFound(w)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	messages := s.service.Messages(parts[1], limit)
	writeJSON(w, http.StatusOK, map[string][]Message{"messages": messages})
}

func (s *Server) sendMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req SendMessageRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	message, err := s.service.SendMessage(req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, message)
}

func (s *Server) messageSubroutes(w http.ResponseWriter, r *http.Request) {
	if !strings.HasSuffix(r.URL.Path, "/status") || r.Method != http.MethodPatch {
		writeNotFound(w)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 {
		writeNotFound(w)
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	message, err := s.service.UpdateMessageStatus(parts[1], req.Status)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, message)
}

func (s *Server) createMediaUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req MediaUploadRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	result, err := s.service.CreateMediaUpload(req, userIDFromHeader(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) confirmMediaUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req struct {
		MediaID string `json:"media_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	media, err := s.service.ConfirmMediaUpload(req.MediaID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":                "processing",
		"thumbnail_ready_in_ms": 2000,
		"media":                 media,
	})
}

func (s *Server) updateMyProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		writeMethodNotAllowed(w)
		return
	}
	var req struct {
		DisplayName   string `json:"display_name"`
		About         string `json:"about"`
		AvatarMediaID string `json:"avatar_media_id"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	user, err := s.service.UpdateProfile(userIDFromHeader(r), req.DisplayName, req.About, req.AvatarMediaID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"updated_at": user.UpdatedAt, "profile": user})
}

func (s *Server) syncContacts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req struct {
		HashedNumbers []string `json:"hashed_numbers"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	users := s.service.SyncContacts(req.HashedNumbers)
	writeJSON(w, http.StatusOK, map[string][]User{"contacts": users})
}

func (s *Server) userSubroutes(w http.ResponseWriter, r *http.Request) {
	if !strings.HasSuffix(r.URL.Path, "/profile") || r.Method != http.MethodGet {
		writeNotFound(w)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 {
		writeNotFound(w)
		return
	}
	user, err := s.service.Profile(parts[1])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (s *Server) keySubroutes(w http.ResponseWriter, r *http.Request) {
	if !strings.HasSuffix(r.URL.Path, "/prekey-bundle") || r.Method != http.MethodGet {
		writeNotFound(w)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 {
		writeNotFound(w)
		return
	}
	bundle, err := s.service.PreKeyBundle(parts[1])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bundle)
}

func (s *Server) unlockVault(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}
	var req struct {
		UserID string `json:"user_id"`
		Secret string `json:"secret"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	chats, err := s.service.UnlockVault(req.UserID, req.Secret)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]Chat{"locked_chats": chats})
}

func withJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if errors.Is(err, ErrNotFound) {
		status = http.StatusNotFound
	}
	if errors.Is(err, ErrInvalidVaultSecret) {
		status = http.StatusUnauthorized
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeMethodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func writeNotFound(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
}

func userIDFromHeader(r *http.Request) string {
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if userID == "" {
		return "anonymous"
	}
	return userID
}
