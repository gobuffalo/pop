package slices

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/require"
)

func Test_UUID_Scan_Empty(t *testing.T) {
	empty := UUID{}
	value, err := empty.Value()
	require.NoError(t, err)

	var scanned UUID
	require.NoError(t, scanned.Scan(value))
	require.Len(t, scanned, 0)
}

func Test_UUID_Scan_RejectsMalformedArray(t *testing.T) {
	var u UUID
	require.Error(t, u.Scan([]byte("{},{}")))
}

func Test_UUID_JSON_Unmarshal(t *testing.T) {
	r := require.New(t)

	a, err := uuid.NewV4()
	r.NoError(err)
	b, err := uuid.NewV4()
	r.NoError(err)
	x := fmt.Sprintf("[%q, %q]", a, b)
	s := UUID{}
	r.NoError(json.Unmarshal([]byte(x), &s))
	r.Equal(UUID{a, b}, s)
}

func Test_UUID_JSON_Marshal(t *testing.T) {
	r := require.New(t)

	a, err := uuid.NewV4()
	r.NoError(err)
	b, err := uuid.NewV4()
	r.NoError(err)
	x := fmt.Sprintf("[%q,%q]", a, b)

	s := UUID{a, b}
	bb, err := json.Marshal(s)
	r.NoError(err)
	r.Equal(x, string(bb))
}
