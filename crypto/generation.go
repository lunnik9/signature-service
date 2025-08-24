package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
)

// KeyPair defines the contract for a cryptographic key pair.
type KeyPair interface {
	// Marshal returns the PEM-encoded public and private keys.
	Marshal() (publicKey []byte, privateKey []byte, err error)
	// Unmarshal decodes PEM-encoded public and private keys.
	Unmarshal(privateKey []byte) error
	// Algorithm returns the algorithm used for this KeyPair.
	Algorithm() Algorithm
}

// KeyGenerator defines the contract for a key pair generator.
type KeyGenerator interface {
	// Generate creates a new KeyPair.
	Generate() (KeyPair, error)
}

// NewKeyGenerator creates a new KeyGenerator for the specified algorithm.
func NewKeyGenerator(s Algorithm) (KeyGenerator, error) {
	switch s {
	case RSA:
		return &RSAGenerator{}, nil
	case ECC:
		return &ECCGenerator{}, nil
	default:
		return nil, ErrorAlgorithmUnsupported
	}
}

// RSAGenerator generates an RSA key pair.
type RSAGenerator struct{}

// Generate creates a new RSAKeyPair.
func (g *RSAGenerator) Generate() (KeyPair, error) {
	// Security has been ignored for the sake of simplicity.
	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		return nil, err
	}

	return &RSAKeyPair{
		Public:  &key.PublicKey,
		Private: key,
	}, nil
}

// ECCGenerator generates an ECDSA key pair.
type ECCGenerator struct{}

// Generate creates a new ECCKeyPair.
func (g *ECCGenerator) Generate() (KeyPair, error) {
	// Security has been ignored for the sake of simplicity.
	key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		return nil, err
	}

	return &ECCKeyPair{
		Public:  &key.PublicKey,
		Private: key,
	}, nil
}
