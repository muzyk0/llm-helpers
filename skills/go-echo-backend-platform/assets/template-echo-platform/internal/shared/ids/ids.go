package ids

import (
	"crypto/rand"
	"encoding/hex"
)

type Generator interface {
	New() (string, error)
}

type RandomGenerator struct{}

func (RandomGenerator) New() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
