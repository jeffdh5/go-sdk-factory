package gx

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// SchemaFor returns a JSON Schema describing how encoding/json encodes T, in
// the subset the Interactions API accepts. It is used for structured output
// (InteractAs) and tool parameters (NewTool), and can be passed to
// WithResponseSchema.
//
// Mapping: string, bool, integers ("integer"), floats ("number"), slices and
// arrays ("array"), []byte ("string"), time.Time ("string", date-time),
// map[string]V ("object" with additionalProperties), and structs ("object").
// Struct fields follow encoding/json naming (json tag, "-" skips, embedded
// structs are flattened); a field is required unless its tag has omitempty or
// omitzero. Interfaces, channels, funcs, complex numbers, non-string map keys
// and recursive types are rejected with an error.
func SchemaFor[T any]() (map[string]any, error) {
	return schemaOf(reflect.TypeFor[T](), map[reflect.Type]bool{})
}

var (
	timeType      = reflect.TypeFor[time.Time]()
	rawJSONType   = reflect.TypeFor[json.RawMessage]()
	marshalerType = reflect.TypeFor[json.Marshaler]()
)

func schemaOf(t reflect.Type, visiting map[reflect.Type]bool) (map[string]any, error) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch {
	case t == timeType:
		return map[string]any{"type": "string", "format": "date-time"}, nil
	case t == rawJSONType:
		return nil, fmt.Errorf("gx: SchemaFor: %v has no fixed schema", t)
	case t.Implements(marshalerType) || reflect.PointerTo(t).Implements(marshalerType):
		return nil, fmt.Errorf("gx: SchemaFor: %v implements json.Marshaler, its schema cannot be derived", t)
	}
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}, nil
	case reflect.Bool:
		return map[string]any{"type": "boolean"}, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}, nil
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}, nil
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 && t.Kind() == reflect.Slice {
			return map[string]any{"type": "string"}, nil // base64, as encoding/json does
		}
		items, err := schemaOf(t.Elem(), visiting)
		if err != nil {
			return nil, err
		}
		return map[string]any{"type": "array", "items": items}, nil
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return nil, fmt.Errorf("gx: SchemaFor: map key of %v must be a string", t)
		}
		v, err := schemaOf(t.Elem(), visiting)
		if err != nil {
			return nil, err
		}
		return map[string]any{"type": "object", "additionalProperties": v}, nil
	case reflect.Struct:
		if visiting[t] {
			return nil, fmt.Errorf("gx: SchemaFor: recursive type %v is not supported", t)
		}
		visiting[t] = true
		defer delete(visiting, t)
		props := map[string]any{}
		var required []string
		if err := structFields(t, visiting, props, &required); err != nil {
			return nil, err
		}
		s := map[string]any{"type": "object", "properties": props}
		if len(required) > 0 {
			s["required"] = required
		}
		return s, nil
	}
	return nil, fmt.Errorf("gx: SchemaFor: unsupported type %v", t)
}

func structFields(t reflect.Type, visiting map[reflect.Type]bool, props map[string]any, required *[]string) error {
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, rest, _ := strings.Cut(tag, ",")
		optional := strings.Contains(","+rest+",", ",omitempty,") || strings.Contains(","+rest+",", ",omitzero,")
		if f.Anonymous && name == "" {
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				if err := structFields(ft, visiting, props, required); err != nil {
					return err
				}
				continue
			}
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		s, err := schemaOf(f.Type, visiting)
		if err != nil {
			return fmt.Errorf("%w (field %s.%s)", err, t.Name(), f.Name)
		}
		props[name] = s
		if !optional {
			*required = append(*required, name)
		}
	}
	return nil
}
