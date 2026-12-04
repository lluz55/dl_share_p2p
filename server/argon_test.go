package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestArgon2idRoundTrip(t *testing.T) {
	enc, err := hashSecretArgon2id("s3cret")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, "$argon2id$v=19$m=") {
		t.Fatalf("unexpected format %q", enc)
	}
	if !verifyArgon2id("s3cret", enc) || verifyArgon2id("nope", enc) {
		t.Error("verify mismatch")
	}
	if verifyArgon2id("x", "$argon2id$v=19$m=99999999,t=1,p=1$YWJj$YWJj") {
		t.Error("oversized params must be rejected")
	}
}

func TestLegacyHashUpgradedOnLogin(t *testing.T) {
	s, _ := NewPasswordStore("")
	_ = s.Add(PasswordRecord{ID: "a", Salt: "salt", Hash: hashSecret("pw", "salt"), CreatedAt: time.Now()})
	if s.Consume("bad") {
		t.Fatal("bad password accepted")
	}
	if !s.Consume("pw") {
		t.Fatal("legacy login failed")
	}
	rec := s.List()[0]
	if !strings.HasPrefix(rec.Hash, argonPrefix) {
		t.Fatalf("record not upgraded: %q", rec.Hash)
	}
	if !s.Consume("pw") || s.Consume("bad") {
		t.Error("login after upgrade misbehaves")
	}
}

func TestGetClientIPTrust(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("CF-Connecting-IP", "1.2.3.4")
	r.RemoteAddr = "203.0.113.9:5555"
	if got := getClientIP(r); got != "203.0.113.9" {
		t.Errorf("untrusted peer: got %q", got)
	}
	r.RemoteAddr = "127.0.0.1:5555"
	if got := getClientIP(r); got != "1.2.3.4" {
		t.Errorf("loopback peer: got %q", got)
	}
	r.RemoteAddr = "[::1]:5555"
	if got := getClientIP(r); got != "1.2.3.4" {
		t.Errorf("v6 loopback: got %q", got)
	}
}
