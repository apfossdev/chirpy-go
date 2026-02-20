package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHashAndComparePassword(t *testing.T) {
	pass := "supersecret"

	hash, err := HashPassword(pass)
	if err != nil {
		t.Fatal(err)
	}

	ok, err := CheckPasswordHash(pass, hash)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("password should match")
	}

	ok, _ = CheckPasswordHash("wrong", hash)
	if ok {
		t.Fatal("password should not match")
	}
}

func TestJWTValid(t *testing.T) {
	id := uuid.New()
	secret := "secret"

	token, err := MakeJWT(id, secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	out, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatal(err)
	}

	if out != id {
		t.Fatal("ids do not match")
	}
}

func TestJWTExpired(t *testing.T) {
	id := uuid.New()

	token, _ := MakeJWT(id, "secret", -time.Minute)

	_, err := ValidateJWT(token, "secret")
	if err == nil {
		t.Fatal("expected expired token error")
	}
}

func TestJWTWrongSecret(t *testing.T) {
	id := uuid.New()

	token, _ := MakeJWT(id, "secret1", time.Minute)

	_, err := ValidateJWT(token, "secret2")
	if err == nil {
		t.Fatal("expected invalid signature error")
	}
}