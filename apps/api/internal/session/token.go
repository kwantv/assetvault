package session

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

const tokenLength = 32

var ErrInvalidToken = errors.New("invalid session token")

func GenerateToken() (string, []byte, error) {
	tokenBytes := make([]byte, tokenLength)

	if _, err := rand.Read(tokenBytes); err != nil {
		return "", nil, err
	}

	token := base64.RawURLEncoding.EncodeToString(tokenBytes)

	tokenHash := HashToken(token)

	return token, tokenHash, nil
}

func ParseToken(token string) ([]byte, error) {
	if len(token) != base64.RawURLEncoding.EncodedLen(tokenLength) {
		return nil, ErrInvalidToken
	}

	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if len(decoded) != tokenLength {
		return nil, ErrInvalidToken
	}

	// Require the canonical unpadded URL-safe Base64 representation.
	if base64.RawURLEncoding.EncodeToString(decoded) != token {
		return nil, ErrInvalidToken
	}

	return HashToken(token), nil
}

func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
