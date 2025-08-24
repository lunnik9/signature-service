package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"fiskaly/signature-service/crypto"
	"fiskaly/signature-service/domain"
)

type mockSigService struct {
	CreateDeviceFunc      func(label string, algorithm crypto.Algorithm) (domain.Device, error)
	SignFunc              func(deviceID string, data []byte) (domain.Signature, error)
	ListDevicesFunc       func() ([]domain.Device, error)
	ListSignaturesFunc    func(deviceID string) ([]domain.Signature, error)
	lastCreateDeviceLabel string
	lastCreateDeviceAlg   crypto.Algorithm
	lastSignDeviceID      string
	lastSignData          []byte
	lastListSignaturesID  string
}

func (m *mockSigService) CreateDevice(label string, algorithm crypto.Algorithm) (domain.Device, error) {
	m.lastCreateDeviceLabel = label
	m.lastCreateDeviceAlg = algorithm
	if m.CreateDeviceFunc != nil {
		return m.CreateDeviceFunc(label, algorithm)
	}
	return domain.Device{}, nil
}

func (m *mockSigService) Sign(deviceID string, data []byte) (domain.Signature, error) {
	m.lastSignDeviceID = deviceID
	m.lastSignData = data
	if m.SignFunc != nil {
		return m.SignFunc(deviceID, data)
	}
	return domain.Signature{}, nil
}

func (m *mockSigService) ListDevices() ([]domain.Device, error) {
	if m.ListDevicesFunc != nil {
		return m.ListDevicesFunc()
	}
	return nil, nil
}

func (m *mockSigService) ListSignatures(deviceID string) ([]domain.Signature, error) {
	m.lastListSignaturesID = deviceID
	if m.ListSignaturesFunc != nil {
		return m.ListSignaturesFunc(deviceID)
	}
	return nil, nil
}

type errorResponse struct {
	Errors []string `json:"errors"`
}
type okResponse struct {
	Data json.RawMessage `json:"data"`
}

func decodeErrorBody(t *testing.T, rr *httptest.ResponseRecorder) errorResponse {
	t.Helper()
	var er errorResponse
	_ = json.Unmarshal(rr.Body.Bytes(), &er)
	return er
}

func decodeDataArrayLen(t *testing.T, rr *httptest.ResponseRecorder) int {
	t.Helper()
	var or okResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &or); err != nil {
		return -1
	}
	var arr []any
	if err := json.Unmarshal(or.Data, &arr); err != nil {
		return -1
	}
	return len(arr)
}

type mockKeys struct {
}

func (k *mockKeys) Marshal() (publicKey []byte, privateKey []byte, err error) {
	return []byte("publicKey"), []byte("privateKey"), nil
}
func (k *mockKeys) Unmarshal(privateKey []byte) error {
	return nil
}
func (k *mockKeys) Algorithm() crypto.Algorithm {
	return crypto.RSA
}

func TestCreateDevice_MethodNotAllowed(t *testing.T) {
	s := NewServer(":0", &mockSigService{})
	req := httptest.NewRequest(http.MethodGet, "/api/v0/devices", nil)
	rr := httptest.NewRecorder()

	s.CreateDevice(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
	er := decodeErrorBody(t, rr)
	if len(er.Errors) == 0 {
		t.Fatalf("expected error message in body")
	}
}

func TestCreateDevice_InvalidJSON(t *testing.T) {
	s := NewServer(":0", &mockSigService{})
	req := httptest.NewRequest(http.MethodPost, "/api/v0/devices", bytes.NewBufferString("{bad json"))
	rr := httptest.NewRecorder()

	s.CreateDevice(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
	er := decodeErrorBody(t, rr)
	if len(er.Errors) == 0 || er.Errors[0] != "Invalid device request" {
		t.Fatalf("unexpected error body: %+v", er)
	}
}

func TestCreateDevice_Conflict_AlreadyExists(t *testing.T) {
	mock := &mockSigService{
		CreateDeviceFunc: func(label string, algorithm crypto.Algorithm) (domain.Device, error) {
			return domain.Device{}, domain.ErrorDeviceAlreadyExists
		},
	}
	s := NewServer(":0", mock)

	body, _ := json.Marshal(CreateDeviceRequest{
		Label:     "pos01",
		Algorithm: "RSA",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v0/devices", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	s.CreateDevice(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected %d, got %d", http.StatusConflict, rr.Code)
	}
	er := decodeErrorBody(t, rr)
	if len(er.Errors) == 0 || er.Errors[0] != domain.ErrorDeviceAlreadyExists.Error() {
		t.Fatalf("unexpected error body: %+v", er)
	}
}

func TestCreateDevice_InternalErrorOnCreate(t *testing.T) {
	mock := &mockSigService{
		CreateDeviceFunc: func(label string, algorithm crypto.Algorithm) (domain.Device, error) {
			return domain.Device{}, errors.New("boom")
		},
	}
	s := NewServer(":0", mock)

	body, _ := json.Marshal(CreateDeviceRequest{
		Label:     "pos02",
		Algorithm: "RSA",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v0/devices", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	s.CreateDevice(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
	er := decodeErrorBody(t, rr)
	if len(er.Errors) == 0 || er.Errors[0] != "Failed to create device" {
		t.Fatalf("unexpected error body: %+v", er)
	}
}

func TestCreateDevice_Success(t *testing.T) {
	mock := &mockSigService{
		CreateDeviceFunc: func(label string, algorithm crypto.Algorithm) (domain.Device, error) {
			// Return a zero-value Device; DTO conversion should handle normal cases.
			return domain.Device{
				Keys: &mockKeys{},
			}, nil
		},
	}
	s := NewServer(":0", mock)

	reqBody, _ := json.Marshal(CreateDeviceRequest{
		Label:     "cashdesk-01",
		Algorithm: "RSA",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v0/devices", bytes.NewReader(reqBody))
	rr := httptest.NewRecorder()

	s.CreateDevice(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}
	// spot-check that "data" exists
	var or okResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &or); err != nil || len(or.Data) == 0 {
		t.Fatalf("expected data in response, got: %s", rr.Body.String())
	}
	// ensure service received our args
	if mock.lastCreateDeviceLabel != "cashdesk-01" {
		t.Fatalf("expected label to be recorded")
	}
	if mock.lastCreateDeviceAlg != "RSA" {
		t.Fatalf("expected algorithm to be recorded")
	}
}

func TestListDevices_MethodNotAllowed(t *testing.T) {
	s := NewServer(":0", &mockSigService{})
	req := httptest.NewRequest(http.MethodPost, "/api/v0/devices/list", nil)
	rr := httptest.NewRecorder()

	s.ListDevices(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestListDevices_InternalError(t *testing.T) {
	mock := &mockSigService{
		ListDevicesFunc: func() ([]domain.Device, error) {
			return nil, errors.New("db down")
		},
	}
	s := NewServer(":0", mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v0/devices/list", nil)
	rr := httptest.NewRecorder()

	s.ListDevices(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
	er := decodeErrorBody(t, rr)
	if len(er.Errors) == 0 || er.Errors[0] != "Failed to get device" {
		t.Fatalf("unexpected error body: %+v", er)
	}
}

func TestListDevices_Success(t *testing.T) {
	mock := &mockSigService{
		ListDevicesFunc: func() ([]domain.Device, error) {
			// two placeholder devices
			return []domain.Device{{
				Keys: &mockKeys{},
			}, {
				Keys: &mockKeys{},
			}}, nil
		},
	}
	s := NewServer(":0", mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v0/devices/list", nil)
	rr := httptest.NewRecorder()

	s.ListDevices(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	if got := decodeDataArrayLen(t, rr); got != 2 {
		t.Fatalf("expected data array of len 2, got %d; body: %s", got, rr.Body.String())
	}
}
