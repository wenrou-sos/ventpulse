package domain

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
)

type ID string

func NewID(prefix string, now time.Time) ID {
	var b [5]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ID(prefix + "_" + strings.ReplaceAll(now.UTC().Format("20060102150405.000000000"), ".", ""))
	}
	return ID(prefix + "_" + hex.EncodeToString(b[:]))
}
func (id ID) Empty() bool    { return strings.TrimSpace(string(id)) == "" }
func (id ID) String() string { return string(id) }
