package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SitnikovArtem06/dns-manager/internal/dns"
)

type mockDNSService struct {
	listResult []string
	listErr    error

	addErr error
	addIP  string

	removeErr error
	removeIP  string
}

func (m *mockDNSService) List() ([]string, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.listResult, nil
}

func (m *mockDNSService) Add(ip string) error {
	m.addIP = ip
	return m.addErr
}

func (m *mockDNSService) Remove(ip string) error {
	m.removeIP = ip
	return m.removeErr
}

func TestHandlerListSuccess(t *testing.T) {
	t.Parallel()

	svc := &mockDNSService{
		listResult: []string{"1.1.1.1", "8.8.8.8"},
	}
	h := NewHandler(svc, log.New(io.Discard, "", 0))

	req := httptest.NewRequest(http.MethodGet, "/dns", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp dnsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(resp.Servers) != 2 || resp.Servers[0] != "1.1.1.1" || resp.Servers[1] != "8.8.8.8" {
		t.Fatalf("unexpected servers: %#v", resp.Servers)
	}
}

func TestHandlerListInternalError(t *testing.T) {
	t.Parallel()

	svc := &mockDNSService{listErr: errors.New("db down")}
	h := NewHandler(svc, log.New(io.Discard, "", 0))

	req := httptest.NewRequest(http.MethodGet, "/dns", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	assertErrorMessage(t, rec.Body.Bytes(), "internal server error")
}

func TestHandlerAddSuccess(t *testing.T) {
	t.Parallel()

	svc := &mockDNSService{}
	h := NewHandler(svc, log.New(io.Discard, "", 0))

	body := bytes.NewBufferString(`{"ip":"8.8.8.8"}`)
	req := httptest.NewRequest(http.MethodPost, "/dns", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if svc.addIP != "8.8.8.8" {
		t.Fatalf("expected Add to be called with 8.8.8.8, got %q", svc.addIP)
	}
}

func TestHandlerAddInvalidJSON(t *testing.T) {
	t.Parallel()

	svc := &mockDNSService{}
	h := NewHandler(svc, log.New(io.Discard, "", 0))

	body := bytes.NewBufferString(`{"ip":}`)
	req := httptest.NewRequest(http.MethodPost, "/dns", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	assertErrorMessage(t, rec.Body.Bytes(), "invalid json body")
}

func TestHandlerAddInvalidIP(t *testing.T) {
	t.Parallel()

	svc := &mockDNSService{addErr: dns.ErrInvalidIp}
	h := NewHandler(svc, log.New(io.Discard, "", 0))

	body := bytes.NewBufferString(`{"ip":"bad-ip"}`)
	req := httptest.NewRequest(http.MethodPost, "/dns", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	assertErrorMessage(t, rec.Body.Bytes(), dns.ErrInvalidIp.Error())
}

func TestHandlerDeleteNotFound(t *testing.T) {
	t.Parallel()

	svc := &mockDNSService{removeErr: dns.ErrNotFound}
	h := NewHandler(svc, log.New(io.Discard, "", 0))

	req := httptest.NewRequest(http.MethodDelete, "/dns/8.8.8.8", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}

	if svc.removeIP != "8.8.8.8" {
		t.Fatalf("expected Remove to be called with 8.8.8.8, got %q", svc.removeIP)
	}

	assertErrorMessage(t, rec.Body.Bytes(), dns.ErrNotFound.Error())
}

func assertErrorMessage(t *testing.T, body []byte, want string) {
	t.Helper()

	var resp dnsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.Error != want {
		t.Fatalf("unexpected error message, want %q, got %q", want, resp.Error)
	}
}
