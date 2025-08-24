package service

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"

	"fiskaly/signature-service/crypto"
	"fiskaly/signature-service/domain"
)

// locker is an interface for locking and unlocking devices.
// The task mentioned that in future we may want to move to a relational database,
// so it may or may not be replaced with sql transaction.
// For now, it will prevent concurrent read and write by the same device id and also preserve counter.
//
// Interface because later it could be replaced with some distributed locking that would require tests.
type locker interface {
	Lock(deviceID string)
	Unlock(deviceID string)
}

type deviceRepository interface {
	Create(device domain.Device) error
	Get(id string) (domain.Device, bool)
	List() ([]domain.Device, error)
	Update(device domain.Device) error
}

type signatureRepository interface {
	Create(signature domain.Signature) error
	List(deviceID string) ([]domain.Signature, error)
}

type signatureService struct {
	locker              locker
	deviceRepository    deviceRepository
	signatureRepository signatureRepository
}

func NewSignatureService(locker locker,
	deviceRepository deviceRepository,
	signatureRepository signatureRepository) *signatureService {
	return &signatureService{
		locker:              locker,
		deviceRepository:    deviceRepository,
		signatureRepository: signatureRepository,
	}
}

func (s *signatureService) CreateDevice(label string, algorithm crypto.Algorithm) (domain.Device, error) {
	gen, err := crypto.NewKeyGenerator(algorithm)
	if err != nil {
		return domain.Device{}, err
	}

	keyPair, err := gen.Generate()
	if err != nil {
		return domain.Device{}, err
	}

	id := uuid.New()

	device := domain.Device{
		ID:               id.String(),
		Label:            label,
		SignatureCounter: 0,
		Keys:             keyPair,
		CreatedAt:        time.Now(),
		LastSignature:    base64.StdEncoding.EncodeToString([]byte(id.String())),
	}

	err = s.deviceRepository.Create(device)
	if err != nil {
		return domain.Device{}, err
	}

	return device, nil
}

func (s *signatureService) Sign(deviceID string, data []byte) (domain.Signature, error) {
	s.locker.Lock(deviceID)
	defer s.locker.Unlock(deviceID)

	device, ok := s.deviceRepository.Get(deviceID)
	if !ok {
		return domain.Signature{}, domain.ErrorDeviceNotFound
	}

	signer, err := crypto.NewSigner(device.Keys)
	if err != nil {
		return domain.Signature{}, err
	}

	sign, err := signer.Sign(data)
	if err != nil {
		return domain.Signature{}, err
	}

	res := base64.StdEncoding.EncodeToString(sign)

	device.SignatureCounter++

	signature := domain.Signature{
		ID:        uuid.New().String(),
		DeviceID:  deviceID,
		Signature: res,
		Data:      fmt.Sprintf("%d_%s_%s", device.SignatureCounter, res, device.LastSignature),
		Timestamp: time.Now(),
	}

	device.LastSignature = res

	err = s.deviceRepository.Update(device)
	if err != nil {
		return domain.Signature{}, err
	}

	err = s.signatureRepository.Create(signature)
	if err != nil {
		return domain.Signature{}, err
	}

	return signature, nil
}

func (s *signatureService) ListDevices() ([]domain.Device, error) {
	return s.deviceRepository.List()
}

func (s *signatureService) ListSignatures(deviceID string) ([]domain.Signature, error) {
	return s.signatureRepository.List(deviceID)
}
