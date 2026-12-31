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

func (d *Dloa) toStrings() []string {
	ret := []string{d.Registrar.String(), d.PlatformLabel}
	if d.ApplicationLabel != nil {
		ret = append(ret, *d.ApplicationLabel)
	}

	return ret
}

func (d *Dloa) fromStrings(values []string) error {
	if len(values) < 2 || len(values) > 3 {
		return fmt.Errorf("invalid array length: %d", len(values))
	}

	registrar, err := url.Parse(values[0])
	if err != nil {
		return err
	}

	*d = Dloa{Registrar: *registrar, PlatformLabel: values[1]}
	if len(values) == 3 {
		d.ApplicationLabel = &values[2]
	}

	return nil
}

//nolint:gocritic
func (d Dloa) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.toStrings())
}

func (d *Dloa) UnmarshalJSON(data []byte) error {
	var values []string
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}

	return d.fromStrings(values)
}

//nolint:gocritic
func (d Dloa) MarshalCBOR() ([]byte, error) {
	return em.Marshal(d.toStrings())
}

func (d *Dloa) UnmarshalCBOR(data []byte) error {
	var values []string
	if err := dm.Unmarshal(data, &values); err != nil {
		return err
	}

	return d.fromStrings(values)
}
