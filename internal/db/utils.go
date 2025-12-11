package db

import (
	"crypto/rand"
	"encoding/hex"
)

func generateJoinCode() string {
	bytes := make([]byte, 4) // 8 chars
	if _, err := rand.Read(bytes); err != nil {
		return "defaultcode" 
	}
	return hex.EncodeToString(bytes)
}
