package crypto

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
)

// RSAKeyPair is a DTO that holds RSA private and public keys.
type RSAKeyPair struct {
	Public  *rsa.PublicKey
	Private *rsa.PrivateKey
}

// Marshal takes an RSAKeyPair and encodes it to be written on disk.
// It returns the public and the private key as a byte slice.
func (p *RSAKeyPair) Marshal() ([]byte, []byte, error) {
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(p.Private)
	publicKeyBytes := x509.MarshalPKCS1PublicKey(p.Public)

	encodedPrivate := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA_PRIVATE_KEY",
		Bytes: privateKeyBytes,
	})

	encodePublic := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA_PUBLIC_KEY",
		Bytes: publicKeyBytes,
	})

	return encodePublic, encodedPrivate, nil
}

// Unmarshal assembles an RSAKeyPair from an encoded private key.
func (p *RSAKeyPair) Unmarshal(privateKeyBytes []byte) error {
	block, _ := pem.Decode(privateKeyBytes)
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return err
	}

	p.Private = privateKey
	p.Public = &privateKey.PublicKey

	return nil
}

func (p *RSAKeyPair) Algorithm() Algorithm {
	return RSA
}
