// Copyright 2020 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package eat

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSUEID_JSONMarshal_OK(t *testing.T) {
	expectedUEIDRAND := MustUEIDFromBytes([]byte{
		0x01, // RAND
		0xde, 0xad, 0xbe, 0xef, 0xde, 0xad, 0xbe, 0xef,
		0xde, 0xad, 0xbe, 0xef, 0xde, 0xad, 0xbe, 0xef, // 16 bytes
	})
	expectedUEIDEUI := MustUEIDFromBytes([]byte{
		0x02,                               // EUI
		0xde, 0xad, 0xbe, 0xef, 0xde, 0xad, // 6 bytes
	})
	expectedUEIDIMEI := MustUEIDFromBytes([]byte{
		0x03, // IMEI
		0xde, 0xad, 0xbe, 0xef, 0xde, 0xad, 0xbe, 0xef,
		0xde, 0xad, 0xbe, 0xef, 0xde, 0xad, // 14 bytes
	})

	tv := []byte(`{
		"sueids": {
			"RAND": "Ad6tvu_erb7v3q2-796tvu8",
			"EUI": "At6tvu_erQ",
			"IMEI": "A96tvu_erb7v3q2-796t"
		}
	}`)

	var claims ClaimsSet

	err := json.Unmarshal(tv, &claims)
	assert.Nil(t, err)
	assert.NotNil(t, claims.SUEIDs)
	rand, exists := (*claims.SUEIDs)["RAND"]
	assert.True(t, exists)
	assert.Equal(t, *expectedUEIDRAND, rand)
	eui, exists := (*claims.SUEIDs)["EUI"]
	assert.True(t, exists)
	assert.Equal(t, *expectedUEIDEUI, eui)
	imei, exists := (*claims.SUEIDs)["IMEI"]
	assert.True(t, exists)
	assert.Equal(t, *expectedUEIDIMEI, imei)

	encodedJSON, err := claims.MarshalJSON()
	assert.NoError(t, err)
	assert.JSONEq(t, string(tv), string(encodedJSON))

	encodedCBOR, err := claims.MarshalCBOR()
	assert.NoError(t, err)

	var decoded ClaimsSet
	assert.NoError(t, decoded.UnmarshalCBOR(encodedCBOR))
	assert.Equal(t, claims, decoded)
}
