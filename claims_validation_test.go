// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package eat

import (
	"encoding/hex"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClaimsSet_new_claims_decode_negative(t *testing.T) {
	jsonCases := map[string]string{
		"measres extra group element":  `{"measres":[["OS",[["kernel","success"]],"junk"]]}`,
		"measres extra result element": `{"measres":[["OS",[["kernel","success","fail"]]]]}`,
		"measres null system":          `{"measres":[[null,[["kernel","success"]]]]}`,
		"measres null results":         `{"measres":[["OS",null]]}`,
		"measres empty results":        `{"measres":[["OS",[]]]}`,
		"measres null result":          `{"measres":[["OS",[null]]]}`,
		"measres null group":           `{"measres":[null]}`,
		"measres empty":                `{"measres":[]}`,
		"dloas empty":                  `{"dloas":[]}`,
		"dloas null entry":             `{"dloas":[null]}`,
		"dloas relative registrar":     `{"dloas":[["not url","foo"]]}`,
		"dloas empty registrar":        `{"dloas":[["","foo"]]}`,
		"dloas null label":             `{"dloas":[["http://example.com/",null]]}`,
		"sueids empty":                 `{"sueids":{}}`,
		"sueids null entry":            `{"sueids":{"x":null}}`,
	}

	for title, data := range jsonCases {
		t.Run("JSON "+title, func(t *testing.T) {
			var claims ClaimsSet
			assert.Error(t, claims.UnmarshalJSON([]byte(data)))
		})
	}

	cborCases := map[string]string{
		"measres null result":   "a11901128182624f5381f6",
		"measres null group":    "a119011281f6",
		"measres null results":  "a11901128182624f53f6",
		"measres empty results": "a11901128182624f5380",
		"measres empty":         "a119011280",
		"dloas empty":           "a119010d80",
		"dloas null entry":      "a119010d81f6",
		"dloas null label":      "a119010d818263613a62f6",
		"sueids empty":          "a1190101a0",
		"sueids null entry":     "a1190101a16178f6",
	}

	for title, data := range cborCases {
		t.Run("CBOR "+title, func(t *testing.T) {
			decoded, err := hex.DecodeString(data)
			assert.NoError(t, err)

			var claims ClaimsSet
			assert.Error(t, claims.UnmarshalCBOR(decoded))
		})
	}
}

func TestClaimsSet_new_claims_encode_negative(t *testing.T) {
	var nilSUEIDs map[string]UEID

	testCases := map[string]ClaimsSet{
		"nil sueids":       {SUEIDs: &nilSUEIDs},
		"unset sueid":      {SUEIDs: &map[string]UEID{"eth0": {}}},
		"empty dloas":      {DLOAs: &[]Dloa{}},
		"unset dloa":       {DLOAs: &[]Dloa{{}}},
		"relative dloa":    {DLOAs: &[]Dloa{{Registrar: url.URL{Path: "foo"}}}},
		"empty measres":    {MeasurementResults: &[]MeasurementResultsGroup{}},
		"no group results": {MeasurementResults: &[]MeasurementResultsGroup{{System: "OS"}}},
	}

	for title, claims := range testCases {
		t.Run(title, func(t *testing.T) {
			_, err := claims.MarshalCBOR()
			assert.Error(t, err)

			_, err = claims.MarshalJSON()
			assert.Error(t, err)
		})
	}
}

func TestStringOrBinary_nil_BinaryData(t *testing.T) {
	encoded, err := em.Marshal(StringOrBinary{Value: BinaryData(nil)})
	assert.NoError(t, err)
	assert.Equal(t, []byte{0x40}, encoded)
}

func TestClaimsSet_RFC9711_A16_round_trip(t *testing.T) {
	var claims ClaimsSet
	assert.NoError(t, claims.UnmarshalJSON(rfcExampleClaimsSetAttestResultJSON))

	encodedCBOR, err := claims.MarshalCBOR()
	assert.NoError(t, err)

	var decoded ClaimsSet
	assert.NoError(t, decoded.UnmarshalCBOR(encodedCBOR))

	encodedJSON, err := decoded.MarshalJSON()
	assert.NoError(t, err)
	assert.JSONEq(t, string(rfcExampleClaimsSetAttestResultJSON), string(encodedJSON))
}
