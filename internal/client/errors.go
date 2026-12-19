package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type APIError struct {
	Status    int
	Method    string
	Path      string
	RequestID string
	Body      string
	Message   string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s %s: %d %s", e.Method, e.Path, e.Status, e.Message)
	}
	return fmt.Sprintf("%s %s: %d", e.Method, e.Path, e.Status)
}

func (e *APIError) Forbidden() bool { return e.Status == http.StatusForbidden }
func (e *APIError) Unauthorized() bool {
	return e.Status == http.StatusUnauthorized
}
func (e *APIError) NotFound() bool { return e.Status == http.StatusNotFound }

func parseAPIError(method, path, requestID string, status int, body []byte) *APIError {
	err := &APIError{
		Status:    status,
		Method:    method,
		Path:      path,
		RequestID: requestID,
		Body:      Truncate(RedactJSON(body), 2048),
	}
	var envelope struct {
		Errors []struct {
			Status  int    `json:"status"`
			Message string `json:"message"`
		} `json:"errors"`
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &envelope) == nil {
		if len(envelope.Errors) > 0 && envelope.Errors[0].Message != "" {
			err.Message = envelope.Errors[0].Message
		} else if envelope.Error != "" {
			err.Message = envelope.Error
		} else if envelope.Message != "" {
			err.Message = envelope.Message
		}
	}
	if err.Message == "" {
		err.Message = strings.TrimSpace(string(body))
		if len(err.Message) > 200 {
			err.Message = err.Message[:200]
		}
	}
	return err
}

func UserMessage(err error, user string) string {
	var api *APIError
	if AsAPIError(err, &api) {
		switch api.Status {
		case http.StatusUnauthorized:
			return "unauthorized; check credentials or run `jf login`"
		case http.StatusForbidden:
			if user == "" {
				user = "current user"
			}
			return "not permitted for " + user
		case http.StatusNotFound:
			return "not found"
		case http.StatusGone:
			return "endpoint gone (deprecated API)"
		}
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

func AsAPIError(err error, target **APIError) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(*APIError); ok {
		*target = e
		return true
	}
	return false
}

func IsStatus(err error, status int) bool {
	var api *APIError
	if AsAPIError(err, &api) {
		return api.Status == status
	}
	return false
}
