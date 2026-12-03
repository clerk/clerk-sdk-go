package optional

import (
	"encoding/json"
	"reflect"
)

// Bool represents an optional nullable bool for PATCH semantics:
// IsSet false = key absent (do not change); IsSet true and Valid false = null (reset); IsSet true and Valid true = value.
type Bool struct {
	Value bool // The value of the field
	Valid bool // Whether the value is present (i.e. not null)
	IsSet bool // Whether the key was set in the payload or not
}

var (
	_ json.Marshaler   = (*Bool)(nil)
	_ json.Unmarshaler = (*Bool)(nil)
)

func (b *Bool) UnmarshalJSON(data []byte) error {
	// If this method was called, the value was set.
	b.IsSet = true

	if string(data) == "null" {
		b.Valid = false
		return nil
	}

	var temp bool
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}
	b.Value = temp
	b.Valid = true
	return nil
}

func (b Bool) MarshalJSON() ([]byte, error) {
	if !b.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(b.Value)
}

// BoolFromPtr creates a new Bool that is set. A nil b is null.
func BoolFromPtr(b *bool) Bool {
	if b == nil {
		return Bool{false, false, true}
	}
	return Bool{*b, true, true}
}

// BoolValuer extracts the value for this custom type so that go validator can perform its checks on it
func BoolValuer(field reflect.Value) any {
	if b, ok := field.Interface().(Bool); ok {
		return b.Value
	}
	return nil
}
