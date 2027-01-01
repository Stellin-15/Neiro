package httpx

import (
	"encoding/base64"
	"encoding/json"
)

// EncodeCursor hides a page position in an opaque string, so clients do not
// come to depend on what is inside.
func EncodeCursor(position any) string {
	data, err := json.Marshal(position)
	if err != nil {
		return "" // only possible for types that cannot be JSON: a programming error
	}
	return base64.RawURLEncoding.EncodeToString(data)
}

// DecodeCursor reads a cursor back. It came from a client, so it may be rubbish.
func DecodeCursor(cursor string, position any) error {
	data, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, position)
}
