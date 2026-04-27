package nexus

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestServerHealthAndOTPRequest(t *testing.T) {
	service := NewService(NewMemoryStore(fixedClock()), ServiceConfig{OTPValidity: time.Minute})
	server := NewServer(service)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	server.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d", rec.Code)
	}

	body := jsonBody(map[string]string{"phone_number": "+15551234567"})
	req = httptest.NewRequest(http.MethodPost, "/auth/otp/request", body)
	rec = httptest.NewRecorder()
	server.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("otp status = %d body=%s", rec.Code, rec.Body.String())
	}
	if _, ok := service.LastOTP("+15551234567"); !ok {
		t.Fatal("expected otp from request route")
	}
}

func jsonBody(payload interface{}) *bytes.Reader {
	buf := bytes.Buffer{}
	if err := json.NewEncoder(&buf).Encode(payload); err != nil {
		panic(err)
	}
	return bytes.NewReader(buf.Bytes())
}
