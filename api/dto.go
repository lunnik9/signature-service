package api

import (
	"encoding/json"
	"fiskaly/signature-service/crypto"
	"strings"
	"time"

	"fiskaly/signature-service/domain"
)

type DeviceDTO struct {
	ID               string `json:"id"`
	Label            string `json:"label"`
	SignatureCounter uint64 `json:"signatureCounter"`
	Algorithm        string `json:"algorithm"`
	PublicKey        string `json:"publicKey"`
	CreatedAt        string `json:"createdAt"`
	LastSignature    string `json:"lastSignature"`
}

type SignatureDTO struct {
	ID        string
	DeviceID  string
	Data      string
	Signature string
	Timestamp string
}

type CreateDeviceRequest struct {
	Label     string           `json:"label"`
	Algorithm crypto.Algorithm `json:"algorithm"`
}

func (r *CreateDeviceRequest) UnmarshalJSON(b []byte) error {
	var m map[string]interface{}

	err := json.Unmarshal(b, &m)
	if err != nil {
		return err
	}

	r.Label = strings.TrimSpace(m["label"].(string))
	r.Algorithm, err = stringToAlgorithm(strings.TrimSpace(m["algorithm"].(string)))
	if err != nil {
		return err
	}

	return nil
}

type SignRequest struct {
	DeviceID string `json:"deviceId"`
	Data     string `json:"data"`
}

type ListDevicesResponse struct {
	Devices []DeviceDTO `json:"devices"`
}

type ListSignaturesResponse struct {
	Signatures []SignatureDTO `json:"signatures"`
}

func deviceToDTO(device domain.Device) (*DeviceDTO, error) {
	if device.Keys == nil {
		return nil, domain.ErrorDeviceKeysNil
	}

	publicKey, _, err := device.Keys.Marshal()
	if err != nil {
		return nil, err
	}

	return &DeviceDTO{
		ID:               device.ID,
		Label:            device.Label,
		SignatureCounter: device.SignatureCounter,
		Algorithm:        string(device.Keys.Algorithm()),
		PublicKey:        string(publicKey),
		CreatedAt:        device.CreatedAt.Format(time.RFC3339),
		LastSignature:    device.LastSignature,
	}, nil
}

func signatureToDTO(signature domain.Signature) *SignatureDTO {
	return &SignatureDTO{
		ID:        signature.ID,
		DeviceID:  signature.DeviceID,
		Data:      signature.Data,
		Signature: signature.Signature,
		Timestamp: signature.Timestamp.Format(time.RFC3339),
	}
}

func stringToAlgorithm(s string) (crypto.Algorithm, error) {
	switch strings.ToUpper(s) {
	case "RSA":
		return crypto.RSA, nil
	case "ECC":
		return crypto.ECC, nil
	default:
		return "", crypto.ErrorAlgorithmUnsupported
	}
}
