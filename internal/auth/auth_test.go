package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestHashAndCheckPassword(t *testing.T) {
	password := "correct-horse-battery-staple"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}
	if hash == password {
		t.Fatal("hash must not equal the plaintext password")
	}

	tests := []struct {
		name     string
		password string
		hash     string
		wantOK   bool
		wantErr  bool
	}{
		{"correct password", password, hash, true, false},
		{"wrong password", "wrong-password", hash, false, false},
		{"empty password", "", hash, false, false},
		{"malformed hash", password, "not-a-real-hash", false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ok, err := CheckPasswordHash(tc.password, tc.hash)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if ok != tc.wantOK {
				t.Errorf("match = %v, want %v", ok, tc.wantOK)
			}
		})
	}
}

func TestHashPasswordUsesUniqueSalt(t *testing.T) {
	h1, err := HashPassword("same-password")
	if err != nil {
		t.Fatal(err)
	}
	h2, err := HashPassword("same-password")
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Error("hashing the same password twice should produce different hashes")
	}
}

func TestMakeAndValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	token, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT returned error: %v", err)
	}

	got, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("ValidateJWT returned error: %v", err)
	}
	if got != userID {
		t.Errorf("got user ID %v, want %v", got, userID)
	}
}

func TestValidateJWTErrors(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	validToken, _ := MakeJWT(userID, secret, time.Hour)
	expiredToken, _ := MakeJWT(userID, secret, -time.Hour)

	// Token with a different issuer, signed with the right secret
	wrongIssuer, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "someone-else",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject:   userID.String(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	// Token whose subject is not a UUID
	badSubject, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject:   "not-a-uuid",
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		token  string
		secret string
	}{
		{"expired token", expiredToken, secret},
		{"wrong secret", validToken, "other-secret"},
		{"wrong issuer", wrongIssuer, secret},
		{"subject is not a uuid", badSubject, secret},
		{"garbage token", "this.is.not.a.jwt", secret},
		{"empty token", "", secret},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			id, err := ValidateJWT(tc.token, tc.secret)
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if id != uuid.Nil {
				t.Errorf("expected uuid.Nil on error, got %v", id)
			}
		})
	}
}