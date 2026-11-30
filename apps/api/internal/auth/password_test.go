package auth

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "my-super-secret-password"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() returned an error: %v", err)
	}

	if hash == "" {
		t.Fatal("HashPassword() returned an empty hash")
	}
}

func TestVerifyPassword(t *testing.T) {
	password := "my-super-secret-password"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() returned an error: %v", err)
	}

	// Correct password
	match, err := VerifyPassword(password, hash)
	if err != nil {
		t.Fatalf("VerifyPassword() returned an error: %v", err)
	}

	if !match {
		t.Fatal("VerifyPassword() rejected the correct password")
	}

	// Incorrect password
	match, err = VerifyPassword("wrong-password", hash)
	if err != nil {
		t.Fatalf("VerifyPassword() returned an error: %v", err)
	}

	if match {
		t.Fatal("VerifyPassword() accepted an incorrect password")
	}
}

func TestHashPasswordUsesUniqueSalt(t *testing.T) {
	password := "my-super-secret-password"

	firstHash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("first HashPassword() returned an error: %v", err)
	}

	secondHash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("second HashPassword() returned an error: %v", err)
	}

	if firstHash == secondHash {
		t.Fatal("hashing the same password twice should produce different hashes")
	}
}

func TestVerifyPasswordRejectsMalformedHash(t *testing.T) {
	password := "my-super-secret-password"

	validSalt := "AAAAAAAAAAAAAAAAAAAAAA"
	validHash := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

	malformedHashes := []string{
		"",
		"invalid-hash",
		"argon2id",
		"argon2id$v=19$m=65536,t=3,p=2$invalid$invalid",

		// Excessive memory
		"argon2id$v=19$m=262145,t=3,p=2$" + validSalt + "$" + validHash,

		// Excessive iterations
		"argon2id$v=19$m=65536,t=11,p=2$" + validSalt + "$" + validHash,

		// Excessive parallelism
		"argon2id$v=19$m=65536,t=3,p=9$" + validSalt + "$" + validHash,

		// Insufficient memory
		"argon2id$v=19$m=1024,t=3,p=2$" + validSalt + "$" + validHash,
	}

	for i, hash := range malformedHashes {
		t.Run(string(rune('A'+i)), func(t *testing.T) {
			match, err := VerifyPassword(password, hash)

			if err == nil {
				t.Fatal("expected an error for malformed hash")
			}

			if match {
				t.Fatal("VerifyPassword() accepted a malformed hash")
			}
		})
	}
}
