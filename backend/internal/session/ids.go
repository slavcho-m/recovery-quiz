package session

import (
	"crypto/rand"
	"encoding/base64"
	"time"
)

// SystemClock is the real clock.
type SystemClock struct{}

// Now returns the current time.
func (SystemClock) Now() time.Time { return time.Now() }

// CryptoIDs makes session IDs from crypto/rand.
type CryptoIDs struct{}

// idBytes is 128 bits. The ID is the only credential for a session (there
// are no accounts), so it must be unguessable: 128 random bits from a
// cryptographically secure source cannot be enumerated or predicted.
const idBytes = 16

// idLength is the length of an encoded ID: 16 bytes in unpadded base64url.
const idLength = 22

// NewSessionID returns a new random ID of 22 URL-safe characters. It panics
// if the system random source fails: continuing with a weak ID would be worse
// than stopping.
func (CryptoIDs) NewSessionID() string {
	b := make([]byte, idBytes)
	if _, err := rand.Read(b); err != nil {
		panic("session: crypto/rand failed: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// IsValidID reports whether id has the shape of an ID made by NewSessionID.
// The HTTP layer uses it to answer "not found" for anything else without
// touching the store.
func IsValidID(id string) bool {
	if len(id) != idLength {
		return false
	}
	for _, c := range id {
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}
