package client

import (
	"encoding/json"
	"regexp"
	"strings"
)

var secretKey = regexp.MustCompile(`(?i)(token|password|secret)`)

func RedactHeader(key, value string) string {
	if strings.EqualFold(key, "Authorization") {
		return "[redacted]"
	}
	return value
}

func RedactJSON(body []byte) []byte {
	if len(body) == 0 {
		return body
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return redactText(body)
	}
	redactValue(v)
	out, err := json.Marshal(v)
	if err != nil {
		return []byte("[redacted]")
	}
	return out
}

func redactValue(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			if secretKey.MatchString(k) {
				t[k] = "[redacted]"
				continue
			}
			redactValue(child)
		}
	case []any:
		for _, child := range t {
			redactValue(child)
		}
	}
}

func redactText(body []byte) []byte {
	s := string(body)
	s = regexp.MustCompile(`(?i)(bearer\s+)[^\s"]+`).ReplaceAllString(s, `${1}[redacted]`)
	return []byte(s)
}

func Truncate(body []byte, n int) string {
	if len(body) <= n {
		return string(body)
	}
	return string(body[:n])
}
