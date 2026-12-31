// Copyright 2020 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package eat

import (
	"encoding/json"
	"errors"
	"fmt"
)

// StringOrBinary is either tstr or binary-data (BinaryData, to be encoded with base64url for JSON)
type StringOrBinary struct {
	Value interface{}
}

func (s StringOrBinary) MarshalJSON() ([]byte, error) {
	switch s.Value.(type) {
	case BinaryData, string:
		return json.Marshal(s.Value)
	default:
		return nil, fmt.Errorf("invalid type %T", s.Value)
	}
}

// UnmarshalJSON always decodes to a string, as JSON cannot distinguish tstr from
// base64url: decoding the tstr "all" as base64url would re-encode it as "alk".
func (s *StringOrBinary) UnmarshalJSON(data []byte) error {
	var str *string
	if err := json.Unmarshal(data, &str); err != nil || str == nil {
		return fmt.Errorf("invalid value: expected tstr or binary-data")
	}

	s.Value = *str
	return nil
}

func (s StringOrBinary) MarshalCBOR() ([]byte, error) {
	switch t := s.Value.(type) {
	case BinaryData:
		if t == nil {
			// a nil slice would be encoded as null
			t = BinaryData{}
		}
		return em.Marshal(t)
	case string:
		return em.Marshal(t)
	default:
		return nil, fmt.Errorf("invalid type %T", s.Value)
	}
}

func (s *StringOrBinary) UnmarshalCBOR(data []byte) error {
	if len(data) == 0 {
		return errors.New("truncated input")
	}

	majorType := (data[0] & 0xe0) >> 5
	switch majorType {
	case 2:
		var b BinaryData
		if err := dm.Unmarshal(data, &b); err != nil {
			return err
		}

		s.Value = b
	case 3:
		var str string
		if err := dm.Unmarshal(data, &str); err != nil {
			return err
		}

		s.Value = str
	default:
		return fmt.Errorf("invalid value: expected tstr or binary-data, found major type %d", majorType)
	}

	return nil
}
