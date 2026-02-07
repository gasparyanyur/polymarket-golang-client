package signing

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// BuildHMACSignature creates the L2 HMAC signature for API requests
// message = timestamp + method + requestPath + (body if present, with single quotes replaced by double)
func BuildHMACSignature(secret, timestamp, method, requestPath, body string) string {
	decodedSecret, err := base64.URLEncoding.DecodeString(secret)
	if err != nil {
		return ""
	}
	message := fmt.Sprintf("%s%s%s", timestamp, method, requestPath)
	if body != "" {
		message += body
	}
	h := hmac.New(sha256.New, decodedSecret)
	h.Write([]byte(message))
	return base64.URLEncoding.EncodeToString(h.Sum(nil))
}
