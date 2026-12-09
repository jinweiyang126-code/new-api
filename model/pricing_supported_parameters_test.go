package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseSupportedParametersJSON(t *testing.T) {
	require.Nil(t, parseSupportedParametersJSON(""))
	require.Nil(t, parseSupportedParametersJSON("[]"))
	require.Nil(t, parseSupportedParametersJSON("{}"))
	require.Nil(t, parseSupportedParametersJSON("not-json"))

	raw := `[{"name":"prompt","type":"string","required":true}]`
	got := parseSupportedParametersJSON(raw)
	require.NotNil(t, got)
	require.JSONEq(t, raw, string(got))
}
