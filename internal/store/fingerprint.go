package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func Fingerprint(value any) (string, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	d := sha256.Sum256(b)
	return hex.EncodeToString(d[:]), nil
}
