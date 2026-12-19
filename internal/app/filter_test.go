package app

import (
	"encoding/base64"
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/resource"
	"github.com/stretchr/testify/require"
)

func TestFilterAndJWT(t *testing.T) {
	rows := []resource.Row{
		{Key: "docker-local", Cells: []string{"docker-local", "LOCAL"}},
		{Key: "maven", Cells: []string{"maven", "LOCAL"}},
	}
	got := filterRows(rows, "docker")
	require.Len(t, got, 1)
	got = filterRows(rows, "!docker")
	require.Len(t, got, 1)
	require.Equal(t, "maven", got[0].Key)

	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"jfac/users/jdoe","scope":"applied-permissions/admin"}`))
	token := "eyJhbGciOiJub25lIn0." + payload + ".sig"
	sub, admin, _ := decodeJWT(token)
	require.Equal(t, "jdoe", sub)
	require.True(t, admin)
}
