package xplore

import (
	"crypto/md5"
	"encoding/hex"
)

// PasswordHash returns the value clients send in the "pass" parameter: the
// first six MD5 bytes XORed with the following six, in hex.
func PasswordHash(password string) string {
	m := md5.Sum([]byte(password))
	var b [6]byte
	for i := range b {
		b[i] = m[i] ^ m[i+6]
	}
	return hex.EncodeToString(b[:])
}
