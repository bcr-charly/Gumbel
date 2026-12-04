package kernel

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// Les sessions sont portées par un cookie signé (pas de table "sessions" en base).
// La pose du cookie côté HTTP arrive en phase 1B ; voici les primitives.

// Signe calcule la signature HMAC-SHA256 d'une valeur.
func Signe(secret, valeur string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(valeur))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifieSignature contrôle une signature en temps constant.
func VerifieSignature(secret, valeur, signature string) bool {
	attendu := Signe(secret, valeur)
	return hmac.Equal([]byte(attendu), []byte(signature))
}
