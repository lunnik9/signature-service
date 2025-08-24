package crypto

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
)

// Signer defines the contract for a cryptographic signer.
//
// To be honest I think signer seems excessive in this task and its functionality could be replaced by
// KeyPair entirely AT LEAST FOR THESE SPECIFIC ALGORITHMS.
// Note that all the signing functionality involves only keys themselves, and they take literally nothing from the signer.
// But I decided to keep it for two reasons:
// 1. It was specified in the task source files.
// 2. I don't know whether future algorithms would require more than just keys.
type Signer interface {
	// Sign creates a cryptographic signature for the given data.
	Sign(dataToBeSigned []byte) ([]byte, error)
}

// RSASigner implements the Signer interface for the RSA algorithm.
type RSASigner struct {
	keyPair *RSAKeyPair
}

// ECCSigner implements the Signer interface for the ECDSA algorithm.
type ECCSigner struct {
	keyPair *ECCKeyPair
}

// NewSigner creates a new Signer based on the concrete type of the provided KeyPair.
func NewSigner(keyPair KeyPair) (Signer, error) {
	switch kp := keyPair.(type) {
	case *RSAKeyPair:
		return &RSASigner{keyPair: kp}, nil
	case *ECCKeyPair:
		return &ECCSigner{keyPair: kp}, nil
	default:
		return nil, ErrorAlgorithmUnsupported
	}
}

// Sign creates an RSA signature for the given data.
func (s *RSASigner) Sign(dataToBeSigned []byte) ([]byte, error) {
	sum := sha256.Sum256(dataToBeSigned)
	return rsa.SignPKCS1v15(rand.Reader, s.keyPair.Private, crypto.SHA256, sum[:])
}

// Sign creates an ECDSA signature for the given data.
func (s *ECCSigner) Sign(dataToBeSigned []byte) ([]byte, error) {
	sum := sha256.Sum256(dataToBeSigned)
	return ecdsa.SignASN1(rand.Reader, s.keyPair.Private, sum[:])
}
