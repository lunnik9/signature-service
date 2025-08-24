package service_test

import (
	"encoding/base64"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fiskaly/signature-service/crypto"
	"fiskaly/signature-service/domain"
	"fiskaly/signature-service/service"
)

// localLocker is a concrete implementation of the locker interface for tests.
type localLocker struct {
	mu sync.Mutex
}

func (l *localLocker) Lock(deviceID string) {
	l.mu.Lock()
}

func (l *localLocker) Unlock(deviceID string) {
	l.mu.Unlock()
}

// mockDeviceRepository is a mock implementation of the deviceRepository interface.
type mockDeviceRepository struct {
	mu          sync.Mutex
	devices     map[string]domain.Device
	updateDelay time.Duration
}

func newMockDeviceRepository() *mockDeviceRepository {
	return &mockDeviceRepository{
		devices: make(map[string]domain.Device),
	}
}

func (m *mockDeviceRepository) Create(device domain.Device) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.devices[device.ID] = device
	return nil
}

func (m *mockDeviceRepository) Get(id string) (domain.Device, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	device, ok := m.devices[id]
	return device, ok
}

func (m *mockDeviceRepository) List() ([]domain.Device, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var allDevices []domain.Device
	for _, device := range m.devices {
		allDevices = append(allDevices, device)
	}
	return allDevices, nil
}

func (m *mockDeviceRepository) Update(device domain.Device) error {
	if m.updateDelay > 0 {
		time.Sleep(m.updateDelay)
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	existingDevice, ok := m.devices[device.ID]
	if !ok {
		return fmt.Errorf("device not found: %s", device.ID)
	}

	if device.SignatureCounter != existingDevice.SignatureCounter+1 {
		return fmt.Errorf("concurrent update failed: expected counter to be %d, but got %d",
			existingDevice.SignatureCounter+1, device.SignatureCounter)
	}
	m.devices[device.ID] = device
	return nil
}

type mockSignatureRepository struct {
	mu         sync.Mutex
	signatures []domain.Signature
}

func newMockSignatureRepository() *mockSignatureRepository {
	return &mockSignatureRepository{
		signatures: []domain.Signature{},
	}
}

func (m *mockSignatureRepository) Create(signature domain.Signature) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.signatures = append(m.signatures, signature)
	return nil
}

func (m *mockSignatureRepository) List(deviceID string) ([]domain.Signature, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var deviceSignatures []domain.Signature
	for _, sig := range m.signatures {
		if sig.DeviceID == deviceID {
			deviceSignatures = append(deviceSignatures, sig)
		}
	}
	return deviceSignatures, nil
}

func TestSignatureService_CreateDevice(t *testing.T) {
	deviceRepo := newMockDeviceRepository()
	signatureRepo := newMockSignatureRepository()
	locker := &localLocker{}
	svc := service.NewSignatureService(locker, deviceRepo, signatureRepo)

	label := "test-device"
	algorithm := crypto.RSA

	device, err := svc.CreateDevice(label, algorithm)
	require.NoError(t, err)

	// Assertions for the returned device object
	assert.NotEmpty(t, device.ID)
	assert.Equal(t, label, device.Label)
	assert.Equal(t, uint64(0), device.SignatureCounter)
	assert.NotNil(t, device.Keys)
	assert.False(t, device.CreatedAt.IsZero())
	assert.Equal(t, base64.StdEncoding.EncodeToString([]byte(device.ID)), device.LastSignature)

	// Verify the device was actually stored
	storedDevice, ok := deviceRepo.Get(device.ID)
	require.True(t, ok, "device should be stored in the repository")
	assert.Equal(t, device, storedDevice)
}

func TestSignatureService_Sign_Success(t *testing.T) {
	deviceRepo := newMockDeviceRepository()
	signatureRepo := newMockSignatureRepository()
	locker := &localLocker{}
	svc := service.NewSignatureService(locker, deviceRepo, signatureRepo)

	// 1. Create a device to sign with
	device, err := svc.CreateDevice("signing-device", crypto.ECC)
	require.NoError(t, err)
	originalLastSignature := device.LastSignature

	// 2. Sign data
	dataToSign := []byte("hello world")
	signature, err := svc.Sign(device.ID, dataToSign)
	require.NoError(t, err)

	// 3. Assert signature correctness
	assert.NotEmpty(t, signature.ID)
	assert.Equal(t, device.ID, signature.DeviceID)
	assert.NotEmpty(t, signature.Signature)
	assert.False(t, signature.Timestamp.IsZero())
	expectedDataField := fmt.Sprintf("1_%s_%s", signature.Signature, originalLastSignature)
	assert.Equal(t, expectedDataField, signature.Data)

	// 4. Verify device state was updated correctly
	updatedDevice, ok := deviceRepo.Get(device.ID)
	require.True(t, ok)
	assert.Equal(t, uint64(1), updatedDevice.SignatureCounter)
	assert.Equal(t, signature.Signature, updatedDevice.LastSignature)

	// 5. Verify signature was persisted
	signatures, err := signatureRepo.List(device.ID)
	require.NoError(t, err)
	require.Len(t, signatures, 1)
	assert.Equal(t, signature, signatures[0])
}

func TestSignatureService_ListDevices(t *testing.T) {
	deviceRepo := newMockDeviceRepository()
	signatureRepo := newMockSignatureRepository()
	locker := &localLocker{}
	svc := service.NewSignatureService(locker, deviceRepo, signatureRepo)

	// Create a couple of devices
	_, err := svc.CreateDevice("device-1", crypto.RSA)
	require.NoError(t, err)
	_, err = svc.CreateDevice("device-2", crypto.ECC)
	require.NoError(t, err)

	devices, err := svc.ListDevices()
	require.NoError(t, err)
	assert.Len(t, devices, 2)
}

func TestSignatureService_ListSignatures(t *testing.T) {
	deviceRepo := newMockDeviceRepository()
	signatureRepo := newMockSignatureRepository()
	locker := &localLocker{}
	svc := service.NewSignatureService(locker, deviceRepo, signatureRepo)

	// Create a device and sign data multiple times
	device, err := svc.CreateDevice("multi-signature-device", crypto.RSA)
	require.NoError(t, err)
	_, err = svc.Sign(device.ID, []byte("data1"))
	require.NoError(t, err)
	_, err = svc.Sign(device.ID, []byte("data2"))
	require.NoError(t, err)

	// Create another device to ensure we only get signatures for the specified device
	otherDevice, err := svc.CreateDevice("other-device", crypto.RSA)
	require.NoError(t, err)
	_, err = svc.Sign(otherDevice.ID, []byte("other-data"))
	require.NoError(t, err)

	// List signatures for the first device
	signatures, err := svc.ListSignatures(device.ID)
	require.NoError(t, err)
	assert.Len(t, signatures, 2)
	assert.Equal(t, device.ID, signatures[0].DeviceID)
	assert.Equal(t, device.ID, signatures[1].DeviceID)
}

// TestSignatureService_Sign_Concurrency verifies that the locker correctly serializes
// access to a single device, ensuring atomic updates to the signature counter and chain.
func TestSignatureService_Sign_Concurrency(t *testing.T) {
	deviceID := uuid.New().String()
	keyGen, _ := crypto.NewKeyGenerator(crypto.RSA)
	keyPair, err := keyGen.Generate()
	if err != nil {
		t.Fatal(err)
	}

	initialDevice := domain.Device{
		ID:               deviceID,
		Label:            "concurrent-test-device",
		SignatureCounter: 0,
		Keys:             keyPair,
		CreatedAt:        time.Now(),
		LastSignature:    base64.StdEncoding.EncodeToString([]byte(deviceID)),
	}

	// Setup with mocks that support concurrency testing
	deviceRepo := newMockDeviceRepository()
	deviceRepo.Create(initialDevice) // Pre-load the device for the test
	signatureRepo := newMockSignatureRepository()
	locker := &localLocker{}

	svc := service.NewSignatureService(locker, deviceRepo, signatureRepo)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		deviceRepo.updateDelay = 100 * time.Millisecond
		_, err := svc.Sign(deviceID, []byte("slow data"))
		require.NoError(t, err, "slow sign operation failed")
	}()

	go func() {
		defer wg.Done()
		// No delay for this operation
		deviceRepo.updateDelay = 0
		_, err := svc.Sign(deviceID, []byte("fast data"))
		require.NoError(t, err, "fast sign operation failed")
	}()

	wg.Wait()

	// 1. Check Counter Integrity: The signature counter must have been incremented exactly twice.
	finalDeviceState, _ := deviceRepo.Get(deviceID)
	assert.Equal(t, uint64(2), finalDeviceState.SignatureCounter, "SignatureCounter should be exactly 2")

	// 2. Check Signature History: We must have created exactly two signatures.
	signatures, _ := signatureRepo.List(deviceID)
	require.Len(t, signatures, 2, "There should be exactly 2 signatures created")

	// 3. Check Chain Integrity: The final LastSignature on the device must match
	//    the signature of the *second* operation. This proves the operations were
	//    serialized correctly and didn't use stale data.

	secondSignature := signatureRepo.signatures[1]

	assert.Equal(t, secondSignature.Signature, finalDeviceState.LastSignature, "The final LastSignature on the device must match the second signature created")
}
