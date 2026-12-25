package admin

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
)

// Password hash with PBKDF2-SHA256 from the standard library, in the format
// pbkdf2-sha256:<iterations>:<salt>:<hash> (base64). 600,000 iterations, as OWASP recommends.
const (
	hashPrefix = "pbkdf2-sha256"
	iterations = 600_000
	saltSize   = 16
	keySize    = 32
)

var errInvalidHash = errors.New("invalid ADMIN_PASSWORD_HASH (generate it with: go run ./cmd/admin hash-password)")

// HashPassword hashes the password with a new random salt, in the format ADMIN_PASSWORD_HASH expects.
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keySize)
	if err != nil {
		return "", err
	}

	enc := base64.RawStdEncoding
	return strings.Join([]string{hashPrefix, strconv.Itoa(iterations), enc.EncodeToString(salt), enc.EncodeToString(key)}, ":"), nil
}

type passwordHash struct {
	iterations int
	salt, key  []byte
}

func parsePasswordHash(value string) (passwordHash, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 4 || parts[0] != hashPrefix {
		return passwordHash{}, errInvalidHash
	}

	iter, err := strconv.Atoi(parts[1])
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[2])
	key, keyErr := base64.RawStdEncoding.DecodeString(parts[3])

	if err != nil || saltErr != nil || keyErr != nil || iter < 1 || len(key) == 0 {
		return passwordHash{}, errInvalidHash
	}

	return passwordHash{iterations: iter, salt: salt, key: key}, nil
}

func (h passwordHash) matches(password string) bool {
	key, err := pbkdf2.Key(sha256.New, password, h.salt, h.iterations, len(h.key))
	return err == nil && subtle.ConstantTimeCompare(key, h.key) == 1
}
