package signing

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"time"
)

func Canonical(timestamp, method, path string, body []byte) string {
	sum := sha256.Sum256(body)
	return timestamp + "\n" + method + "\n" + path + "\n" + hex.EncodeToString(sum[:])
}

func Verify(publicKeyBase64, timestamp, method, path, signatureBase64 string, body []byte, now time.Time) error {
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return errors.New("signed command timestamp is invalid")
	}
	when := time.Unix(seconds, 0)
	if when.Before(now.Add(-2*time.Minute)) || when.After(now.Add(2*time.Minute)) {
		return errors.New("signed command timestamp is outside the allowed window")
	}
	key, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("configured command public key is invalid")
	}
	signature, err := base64.StdEncoding.DecodeString(signatureBase64)
	if err != nil || len(signature) != ed25519.SignatureSize {
		return errors.New("command signature is invalid")
	}
	if !ed25519.Verify(ed25519.PublicKey(key), []byte(Canonical(timestamp, method, path, body)), signature) {
		return errors.New("command signature verification failed")
	}
	return nil
}
