package user

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	timeCost    uint32 = 3
	memoryCost  uint32 = 64 * 1024 // KiB
	parallelism uint8  = 2
	saltLength         = 16
	keyLength          = 32

	// Bounds accepted when verifying stored hashes (guards against DoS
	// from a tampered or corrupted hash value).
	minMemoryCost  = 16 * 1024
	maxMemoryCost  = 256 * 1024
	minTimeCost    = 1
	maxTimeCost    = 10
	minParallelism = 1
	maxParallelism = 8
)

// Hash returns a PHC-formatted argon2id hash:
// $argon2id$v=19$m=65536,t=3,p=2$<salt>$<hash>
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	key := argon2.IDKey([]byte(password), salt, timeCost, memoryCost, parallelism, keyLength)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memoryCost, timeCost, parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 5 || parts[0] != "argon2id" {
		return false, fmt.Errorf("invalid password hash format")
	}

	var version, memory, iterations, threads uint32

	if _, err := fmt.Sscanf(
		parts[1],
		"v=%d",
		&version,
	); err != nil {
		return false, fmt.Errorf("parse Argon2 version: %w", err)
	}

	if version != argon2.Version {
		return false, fmt.Errorf("unsupported Argon2 version")
	}

	if _, err := fmt.Sscanf(
		parts[2],
		"m=%d,t=%d,p=%d",
		&memory,
		&iterations,
		&threads,
	); err != nil {
		return false, fmt.Errorf("parse Argon2 parameters: %w", err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false, fmt.Errorf("decode password salt: %w", err)
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("decode password hash: %w", err)
	}

	if memory < minMemoryCost || memory > maxMemoryCost ||
		iterations < minTimeCost || iterations > maxTimeCost ||
		threads < minParallelism || threads > maxParallelism ||
		memory < 8*threads ||
		len(salt) != saltLength ||
		len(expectedHash) != keyLength {
		return false, fmt.Errorf("invalid password hash parameters")
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		uint8(threads),
		uint32(len(expectedHash)),
	)

	if len(actualHash) != len(expectedHash) {
		return false, nil
	}

	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
