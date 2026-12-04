// Package jsonoption holds Field, an optional member of a JSON wire struct.
//
// Field encodes exactly as a samber/mo Option does: absent as null, present as
// its value, and null decodes to absent. Its only methods are the ones
// encoding needs: MarshalJSONTo and UnmarshalJSONFrom, which encoding/json/v2
// calls with the options of the call that reached the Field, MarshalJSON and
// UnmarshalJSON for an encoding/json that is not built on v2, and IsZero, which
// omitzero reads. Only wire structs hold a Field: domain code keeps
// outcome.Option, and a wire struct converts at its decode boundary with
// Option(field).
package jsonoption

import (
	jsonv1 "encoding/json"

	"github.com/go-json-experiment/json"
	"github.com/go-json-experiment/json/jsontext"

	"github.com/CheckPickerUpper/outcome"
)

// Field is an optional member of a JSON wire struct. Its zero value is
// absent, so a member missing from the decoded JSON is absent.
type Field[T any] struct {
	option outcome.Option[T]
}

// Present is a Field holding value.
func Present[T any](value T) Field[T] {
	return Field[T]{option: outcome.Some(value)}
}

// Absent is a Field holding nothing.
func Absent[T any]() Field[T] {
	return Field[T]{option: outcome.None[T]()}
}

// Option is the Field as an outcome.Option: Some for a present Field, None for
// an absent one, the zero Field included.
func Option[T any](field Field[T]) outcome.Option[T] {
	return field.option
}

// FromOption is a Field present when option is Some and absent when it is
// None.
func FromOption[T any](option outcome.Option[T]) Field[T] {
	return Field[T]{option: option}
}

// MarshalJSONTo writes a present Field as its value, with the encoder's
// options, and an absent one as null.
func (field Field[T]) MarshalJSONTo(encoder *jsontext.Encoder) error {
	return outcome.FoldOption(field.option,
		func(value T) error {
			return json.MarshalEncode(encoder, value)
		},
		func() error {
			return encoder.WriteToken(jsontext.Null)
		})
}

// UnmarshalJSONFrom reads null to absent and any other JSON value to a present
// Field holding the value, read with the decoder's options. A value that does
// not decode leaves the Field unchanged and returns the decoding error.
func (field *Field[T]) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	if decoder.PeekKind() == jsontext.KindNull {
		return outcome.FoldOption(outcome.EmptyableToOption(decoder.SkipValue()),
			func(readError error) error {
				return readError
			},
			func() error {
				*field = Absent[T]()
				return nil
			})
	}
	return field.decodePresent(func(into *T) error { return json.UnmarshalDecode(decoder, into) })
}

// MarshalJSON is MarshalJSONTo for an encoding/json that is not built on v2,
// which calls MarshalJSON and has no options to pass on.
func (field Field[T]) MarshalJSON() ([]byte, error) {
	return outcome.FoldOption(field.option, encodePresent[T], encodeAbsent)()
}

func encodePresent[T any](value T) func() ([]byte, error) {
	return func() ([]byte, error) {
		return jsonv1.Marshal(value)
	}
}

func encodeAbsent() func() ([]byte, error) {
	return func() ([]byte, error) {
		return []byte("null"), nil
	}
}

// UnmarshalJSON is UnmarshalJSONFrom for an encoding/json that is not built on
// v2, which calls UnmarshalJSON and has no options to pass on.
func (field *Field[T]) UnmarshalJSON(encoded []byte) error {
	if string(encoded) == "null" {
		*field = Absent[T]()
		return nil
	}
	return field.decodePresent(func(into *T) error { return jsonv1.Unmarshal(encoded, into) })
}

// decodePresent sets the Field present with the value decodeInto reads, and
// leaves it unchanged when decodeInto fails.
func (field *Field[T]) decodePresent(decodeInto func(*T) error) error {
	// The one element of an empty array literal is the zero value of T.
	decoded := [1]T{}
	return outcome.FoldOption(outcome.EmptyableToOption(decodeInto(&decoded[0])),
		func(decodeError error) error {
			return decodeError
		},
		func() error {
			*field = Present(decoded[0])
			return nil
		})
}

// IsZero is true only for an absent Field, so omitzero leaves out absent
// members and keeps every present one.
func (field Field[T]) IsZero() bool {
	return outcome.FoldOption(field.option,
		func(T) bool {
			return false
		},
		func() bool {
			return true
		})
}
