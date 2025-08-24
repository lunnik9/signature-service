package domain

import (
	"time"

	"fiskaly/signature-service/crypto"
)

type Device struct {
	ID               string
	Label            string
	SignatureCounter uint64
	// We will store keys interface in domain entity and marshal/unmarshal them with corresponding methods.
	Keys          crypto.KeyPair
	CreatedAt     time.Time
	LastSignature string
}
