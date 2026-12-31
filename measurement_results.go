// Copyright 2020 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package eat

import (
	"encoding/json"
	"errors"
	"fmt"

	cbor "github.com/fxamacker/cbor/v2"
)

// $$Claims-Set-Claims //= (
//     measurement-results-label =>
//         [ + measurement-results-group ] )

// measurement-results-group = [
//     measurement-system: tstr,
//     measurement-results: [ + individual-result ]
// ]

// individual-result = [
//     result-id:  tstr / binary-data,
//     result:     result-type,
// ]

// result-type = comparison-success /
//               comparison-fail /
//               comparison-not-run /
//               measurement-absent

// comparison-success       = JC< "success",       1 >
// comparison-fail          = JC< "fail",          2 >
// comparison-not-run       = JC< "not-run",       3 >
// measurement-absent       = JC< "absent",        4 >

type MeasurementResultsGroup struct {
	System  string
	Results []IndividualResult
}

func (m MeasurementResultsGroup) validate() error {
	if len(m.Results) == 0 {
		return errors.New("measurement-results must not be empty")
	}

	return nil
}

func (m MeasurementResultsGroup) MarshalJSON() ([]byte, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}

	return json.Marshal([2]any{m.System, m.Results})
}

func (m *MeasurementResultsGroup) UnmarshalJSON(data []byte) error {
	return m.decode(func(first, second any) error {
		return unmarshalPair[json.RawMessage](json.Unmarshal, data, first, second)
	})
}

func (m MeasurementResultsGroup) MarshalCBOR() ([]byte, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}

	return em.Marshal([2]any{m.System, m.Results})
}

func (m *MeasurementResultsGroup) UnmarshalCBOR(data []byte) error {
	return m.decode(func(first, second any) error {
		return unmarshalPair[cbor.RawMessage](dm.Unmarshal, data, first, second)
	})
}

func (m *MeasurementResultsGroup) decode(unmarshal func(first, second any) error) error {
	var system *string // nil if null
	var results []IndividualResult
	if err := unmarshal(&system, &results); err != nil {
		return fmt.Errorf("invalid measurement-results-group: %w", err)
	}

	if system == nil {
		return errors.New("measurement-system must not be null")
	}

	*m = MeasurementResultsGroup{System: *system, Results: results}

	return m.validate()
}

type IndividualResult struct {
	ID   StringOrBinary
	Type ResultType
}

func (i IndividualResult) MarshalJSON() ([]byte, error) {
	return json.Marshal([2]any{i.ID, i.Type})
}

func (i *IndividualResult) UnmarshalJSON(data []byte) error {
	if err := unmarshalPair[json.RawMessage](json.Unmarshal, data, &i.ID, &i.Type); err != nil {
		return fmt.Errorf("invalid individual-result: %w", err)
	}

	return nil
}

func (i IndividualResult) MarshalCBOR() ([]byte, error) {
	return em.Marshal([2]any{i.ID, i.Type})
}

func (i *IndividualResult) UnmarshalCBOR(data []byte) error {
	if err := unmarshalPair[cbor.RawMessage](dm.Unmarshal, data, &i.ID, &i.Type); err != nil {
		return fmt.Errorf("invalid individual-result: %w", err)
	}

	return nil
}

func unmarshalPair[Raw ~[]byte](unmarshal func([]byte, any) error, data []byte, first, second any) error {
	var raw []Raw
	if err := unmarshal(data, &raw); err != nil {
		return err
	}

	if len(raw) != 2 {
		return fmt.Errorf("expected array with two elements, got %d", len(raw))
	}

	if err := unmarshal(raw[0], first); err != nil {
		return err
	}

	return unmarshal(raw[1], second)
}

const (
	ResultTypeInvalid ResultType = iota
	ResultTypeComparisonSuccess
	ResultTypeComparisonFail
	ResultTypeComparisonNotRun
	ResultTypeMeasurementAbsent
)

var resultTypeToString = map[ResultType]string{
	ResultTypeComparisonSuccess: "success",
	ResultTypeComparisonFail:    "fail",
	ResultTypeComparisonNotRun:  "not-run",
	ResultTypeMeasurementAbsent: "absent",
}

var stringToResultType = map[string]ResultType{
	"success": ResultTypeComparisonSuccess,
	"fail":    ResultTypeComparisonFail,
	"not-run": ResultTypeComparisonNotRun,
	"absent":  ResultTypeMeasurementAbsent,
}

type ResultType uint

func (r ResultType) MarshalJSON() ([]byte, error) {
	s, ok := resultTypeToString[r]
	if !ok {
		return nil, fmt.Errorf("out of range value %v for result-type", r)
	}
	return json.Marshal(s)
}

func (r *ResultType) UnmarshalJSON(data []byte) error {
	var t string
	if err := json.Unmarshal(data, &t); err != nil {
		return fmt.Errorf("expected string: %w", err)
	}

	v, ok := stringToResultType[t]
	if !ok {
		return fmt.Errorf("invalid result-type string %q", t)
	}

	*r = v
	return nil
}

func (r ResultType) MarshalCBOR() ([]byte, error) {
	if _, ok := resultTypeToString[r]; !ok {
		return nil, fmt.Errorf("out of range value %d for result-type", r)
	}
	return em.Marshal(uint(r))
}

func (r *ResultType) UnmarshalCBOR(data []byte) error {
	var u uint
	if err := dm.Unmarshal(data, &u); err != nil {
		return fmt.Errorf("expected unsigned integer: %w", err)
	}

	v := ResultType(u)
	if _, ok := resultTypeToString[v]; !ok {
		return fmt.Errorf("out of range value %d for result-type", v)
	}

	*r = v
	return nil
}
