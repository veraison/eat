// Copyright 2020 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package eat

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// Dloa is a single Digital Letter of Approval.
type Dloa struct {
	Registrar        url.URL
	PlatformLabel    string
	ApplicationLabel *string
}

func (d *Dloa) toStrings() ([]string, error) {
	if !d.Registrar.IsAbs() {
		return nil, fmt.Errorf("registrar must be an absolute URI: %q", d.Registrar.String())
	}

	ret := []string{d.Registrar.String(), d.PlatformLabel}
	if d.ApplicationLabel != nil {
		ret = append(ret, *d.ApplicationLabel)
	}

	return ret, nil
}

func (d *Dloa) fromStrings(values []*string) error {
	if len(values) < 2 || len(values) > 3 {
		return fmt.Errorf("invalid array length: %d", len(values))
	}

	for i, value := range values {
		if value == nil {
			return fmt.Errorf("element %d must be a string", i)
		}
	}

	registrar, err := url.Parse(*values[0])
	if err != nil {
		return err
	}
	if !registrar.IsAbs() {
		return fmt.Errorf("registrar must be an absolute URI: %q", *values[0])
	}

	*d = Dloa{Registrar: *registrar, PlatformLabel: *values[1]}
	if len(values) == 3 {
		d.ApplicationLabel = values[2]
	}

	return nil
}

//nolint:gocritic
func (d Dloa) MarshalJSON() ([]byte, error) {
	values, err := d.toStrings()
	if err != nil {
		return nil, err
	}

	return json.Marshal(values)
}

func (d *Dloa) UnmarshalJSON(data []byte) error {
	var values []*string
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}

	return d.fromStrings(values)
}

//nolint:gocritic
func (d Dloa) MarshalCBOR() ([]byte, error) {
	values, err := d.toStrings()
	if err != nil {
		return nil, err
	}

	return em.Marshal(values)
}

func (d *Dloa) UnmarshalCBOR(data []byte) error {
	var values []*string
	if err := dm.Unmarshal(data, &values); err != nil {
		return err
	}

	return d.fromStrings(values)
}
