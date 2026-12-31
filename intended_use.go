// Copyright 2020-2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package eat

import (
	"encoding/json"
	"errors"
	"fmt"
)

const maxIntendedUse = 255 // as per IANA registry; 0 is reserved

var (
	IntendedUseGeneric      = IntendedUse{uint(1)}
	IntendedUseRegistration = IntendedUse{uint(2)}
	IntendedUseProvisioning = IntendedUse{uint(3)}
	IntendedUseCSR          = IntendedUse{uint(4)}
	IntendedUsePoP          = IntendedUse{uint(5)}

	intendedUseToString = map[uint]string{
		1: "generic",
		2: "registration",
		3: "provisioning",
		4: "csr",
		5: "pop",
	}
)

// IntendedUse is extensible via an IANA registry. Unknown values are preserved,
// but can only be encoded in the format they were decoded from.
type IntendedUse struct {
	value any // uint, or string for unknown JSON values
}

func IntendedUseFromUint(value uint) (*IntendedUse, error) {
	if value == 0 || value > maxIntendedUse {
		return nil, fmt.Errorf("out of range value %d for intended-use-type (must be between 1 and %d)",
			value, maxIntendedUse)
	}

	return &IntendedUse{value}, nil
}

func IntendedUseFromString(text string) (*IntendedUse, error) {
	if text == "" {
		return nil, errors.New("intended-use-type must not be empty")
	}

	for value, name := range intendedUseToString {
		if name == text {
			return &IntendedUse{value}, nil
		}
	}

	return &IntendedUse{text}, nil
}

func (i IntendedUse) IsKnown() bool {
	value, ok := i.value.(uint)
	if !ok {
		return false
	}

	_, ok = intendedUseToString[value]
	return ok
}

func (i IntendedUse) String() string {
	switch t := i.value.(type) {
	case string:
		return t
	case uint:
		if name, ok := intendedUseToString[t]; ok {
			return name
		}

		return fmt.Sprintf("%d", t)
	default:
		return ""
	}
}

func (i IntendedUse) MarshalJSON() ([]byte, error) {
	if _, ok := i.value.(string); !ok && !i.IsKnown() {
		return nil, fmt.Errorf("no JSON encoding known for intended-use-type %q", i.String())
	}

	return json.Marshal(i.String())
}

func (i *IntendedUse) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("expected string: %w", err)
	}

	decoded, err := IntendedUseFromString(text)
	if err != nil {
		return err
	}

	*i = *decoded

	return nil
}

func (i IntendedUse) MarshalCBOR() ([]byte, error) {
	value, ok := i.value.(uint)
	if !ok {
		return nil, fmt.Errorf("no CBOR encoding known for intended-use-type %q", i.String())
	}

	return em.Marshal(value)
}

func (i *IntendedUse) UnmarshalCBOR(data []byte) error {
	var value uint
	if err := dm.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("expected unsigned integer: %w", err)
	}

	decoded, err := IntendedUseFromUint(value)
	if err != nil {
		return err
	}

	*i = *decoded

	return nil
}
