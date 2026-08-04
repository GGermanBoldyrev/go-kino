package pagination

import "encoding/base64"

func EncodeCursor(payload string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func DecodeCursor(token string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", &ParseError{Param: "cursor", Message: "malformed cursor"}
	}
	return string(raw), nil
}
