// Copyright 2020-2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package eat

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIntendedUse_known_round_trip(t *testing.T) {
	testCases := []struct {
		value        IntendedUse
		expectedCBOR []byte
		expectedJSON string
	}{
		{IntendedUseGeneric, []byte{0x01}, `"generic"`},
		{IntendedUseRegistration, []byte{0x02}, `"registration"`},
		{IntendedUseProvisioning, []byte{0x03}, `"provisioning"`},
		{IntendedUseCSR, []byte{0x04}, `"csr"`},
		{IntendedUsePoP, []byte{0x05}, `"pop"`},
	}

	for _, tc := range testCases {
		t.Run(tc.value.String(), func(t *testing.T) {
			assert.True(t, tc.value.IsKnown())

			encodedCBOR, err := tc.value.MarshalCBOR()
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedCBOR, encodedCBOR)

			var decoded IntendedUse
			assert.NoError(t, decoded.UnmarshalCBOR(encodedCBOR))
			assert.Equal(t, tc.value, decoded)

			encodedJSON, err := tc.value.MarshalJSON()
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedJSON, string(encodedJSON))

			decoded = IntendedUse{}
			assert.NoError(t, decoded.UnmarshalJSON(encodedJSON))
			assert.Equal(t, tc.value, decoded)
		})
	}
}

func TestIntendedUse_unknown_is_preserved(t *testing.T) {
	for _, data := range [][]byte{
		{0xa1, 0x19, 0x01, 0x13, 0x06},       // {275: 6}
		{0xa1, 0x19, 0x01, 0x13, 0x18, 0xff}, // {275: 255}
	} {
		var claims ClaimsSet
		assert.NoError(t, claims.UnmarshalCBOR(data))
		assert.False(t, claims.IntendedUse.IsKnown())

		encoded, err := claims.MarshalCBOR()
		assert.NoError(t, err)
		assert.Equal(t, data, encoded)

		_, err = claims.MarshalJSON()
		assert.ErrorContains(t, err, "no JSON encoding known for intended-use-type")
	}

	data := `{"intuse":"something-new"}`

	var claims ClaimsSet
	assert.NoError(t, claims.UnmarshalJSON([]byte(data)))
	assert.False(t, claims.IntendedUse.IsKnown())
	assert.Equal(t, "something-new", claims.IntendedUse.String())

	encoded, err := claims.MarshalJSON()
	assert.NoError(t, err)
	assert.JSONEq(t, data, string(encoded))

	_, err = claims.MarshalCBOR()
	assert.ErrorContains(t, err, "no CBOR encoding known for intended-use-type")
}

func TestIntendedUse_invalid(t *testing.T) {
	var decoded IntendedUse

	for _, data := range [][]byte{
		{0x00},             // 0 (reserved)
		{0x19, 0x01, 0x00}, // 256
		{0x20},             // -1
		{0x61, 0x31},       // "1"
		{0xf6},             // null
		{0xf9, 0x3e, 0x00}, // 1.5
	} {
		assert.Error(t, decoded.UnmarshalCBOR(data), "%x", data)
	}

	for _, data := range []string{`""`, `1`, `null`, `{}`} {
		assert.Error(t, decoded.UnmarshalJSON([]byte(data)), data)
	}

	_, err := IntendedUse{}.MarshalCBOR()
	assert.Error(t, err)
	_, err = IntendedUse{}.MarshalJSON()
	assert.Error(t, err)
}
