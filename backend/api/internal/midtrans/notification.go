package midtrans

import (
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// NotificationValid reports whether a payment notification was sent by Midtrans. Midtrans signs it with SHA-512 over
// order_id, status_code, gross_amount and the server key, as plain text in that order. The comparison takes the same
// time whatever the signature is. Only the signature is checked here: the caller must still ask Midtrans about the order,
// because a notification's status is never trusted by itself.
func (c *Client) NotificationValid(orderID, statusCode, grossAmount, signature string) bool {
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + c.serverKey))
	want := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(want), []byte(strings.ToLower(signature))) == 1
}
