package app

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

type jwtClaims struct {
	Sub   string `json:"sub"`
	Exp   int64  `json:"exp"`
	Scope any    `json:"scope"`
	Admin bool   `json:"admin"`
}

func decodeJWT(token string) (sub string, admin bool, exp time.Time) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return "", false, time.Time{}
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		payload, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return "", false, time.Time{}
		}
	}
	var c jwtClaims
	if err := json.Unmarshal(payload, &c); err != nil {
		return "", false, time.Time{}
	}
	admin = c.Admin
	switch s := c.Scope.(type) {
	case string:
		if strings.Contains(s, "admin") || strings.Contains(s, "applied-permissions/admin") {
			admin = true
		}
	case []any:
		for _, v := range s {
			if str, ok := v.(string); ok && strings.Contains(str, "admin") {
				admin = true
			}
		}
	}
	if c.Exp > 0 {
		exp = time.Unix(c.Exp, 0)
	}
	sub = c.Sub
	if i := strings.LastIndex(sub, "/"); i >= 0 {
		sub = sub[i+1:]
	}
	return sub, admin, exp
}
