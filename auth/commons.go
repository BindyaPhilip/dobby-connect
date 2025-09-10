package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
)

type SessionVerifier interface {
	Verify(context.Context, TokenRequest) (User, errors.Error)
}

func LoadRealmFromToken(tokenString string) (realm string, err error) {
	// var userType db.AuthUserType
	var footData map[string]any
	var base64Footer []byte
	var tokenParts = strings.Split(tokenString, ".")
	var originalFooter = tokenParts[len(tokenParts)-1]
	if m := len(originalFooter) % 4; m != 0 {
		originalFooter += strings.Repeat("=", 4-m)
	}
	if base64Footer, err = base64.StdEncoding.DecodeString(originalFooter); err != nil {
		return realm, errors.AuthError[TokenRequest](err, "error reading footer")
	} else if err = json.Unmarshal(base64Footer, &footData); err != nil {
		return realm, errors.AuthError[TokenRequest](err, "error decoding footer")
	} else if _, ok := footData["realm"]; !ok {
		return realm, errors.AuthError[TokenRequest](ErrInvalidToken, "realm data missing in token")
	}
	return footData["realm"].(string), nil
}
