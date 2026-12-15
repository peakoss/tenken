package actions

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"math/rand/v2"
	"unsafe"

	"app/models"
)

// ResetToken hashes with md5 and sha1, draws from math/rand and reads the
// email through unsafe.
func ResetToken(ctx context.Context, user *models.User) (string, error) {
	email := unsafe.Slice(unsafe.StringData(user.Email), len(user.Email))
	sum := md5.Sum(append(email, byte(rand.IntN(256))))
	sum2 := sha1.Sum(sum[:])

	return hex.EncodeToString(sum2[:]), nil
}
