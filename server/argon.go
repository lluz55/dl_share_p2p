package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonPrefix  = "$argon2id$"
	argonTime    = 2
	argonMemKiB  = 19 * 1024
	argonThreads = 1
	argonKeyLen  = 32
	argonSaltLen = 16

	// Upper bounds applied when parsing stored params, so a tampered store
	// file cannot make login allocate unbounded memory/CPU.
	argonMaxMemKiB  = 256 * 1024
	argonMaxTime    = 10
	argonMaxThreads = 16
)

// hashSecretArgon2id returns a PHC-format encoded argon2id hash:
// $argon2id$v=19$m=..,t=..,p=..$salt$hash
func hashSecretArgon2id(secret string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(secret), salt, argonTime, argonMemKiB, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		argonMemKiB, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// verifyArgon2id checks secret against an encoded hash in constant time.
func verifyArgon2id(secret, encoded string) bool {
	parts := strings.Split(encoded, "$")
	// ["", "argon2id", "v=19", "m=..,t=..,p=..", salt, hash]
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	if m == 0 || m > argonMaxMemKiB || t == 0 || t > argonMaxTime || p == 0 || p > argonMaxThreads {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 || len(want) > 128 {
		return false
	}
	got := argon2.IDKey([]byte(secret), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// verifySecret verifies secret against a record, supporting both argon2id and
// legacy sha256(secret+salt) hashes.
func verifySecret(secret string, r PasswordRecord) bool {
	if strings.HasPrefix(r.Hash, argonPrefix) {
		return verifyArgon2id(secret, r.Hash)
	}
	return subtle.ConstantTimeCompare([]byte(r.Hash), []byte(hashSecret(secret, r.Salt))) == 1
}
