// Package va is tiny packaging support validator
package va

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"

	"github.com/natholdallas/natools4go/slice"
)

// validate is the singleton validator instance used across the package.
var validate = newValidator()

// validators caches one validator per name tag. RegisterTagNameFunc cannot be
// applied to an instance that already validated a struct, so each tag needs its
// own instance; a new instance is fully configured before it is published, and
// validator instances are safe for concurrent use afterwards.
var validators sync.Map // map[string]*validator.Validate

// newValidator builds a fully configured instance. Every instance gets the
// custom rules here, since registration cannot happen after first use.
func newValidator() *validator.Validate {
	v := validator.New()
	v.RegisterValidation("required_unless_oneof", requiredUnlessOneOf)
	return v
}

// validatorFor returns the validator that reports field names through the
// nameTag struct tag, falling back to the Go field name for fields without it.
// An empty nameTag keeps the shared default instance.
func validatorFor(nameTag string) *validator.Validate {
	if nameTag == "" {
		return validate
	}
	if v, ok := validators.Load(nameTag); ok {
		return v.(*validator.Validate)
	}
	v := newValidator()
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		if name := f.Tag.Get(nameTag); name != "" {
			return name
		}
		return f.Name
	})
	if actual, ok := validators.LoadOrStore(nameTag, v); ok {
		return actual.(*validator.Validate)
	}
	return v
}

// requiredUnlessOneOf makes a field required unless the referenced field holds
// one of the listed values. The built-in required_unless takes (field, value)
// pairs, so "unless the value is one of several" would need one tag per value;
// this rule takes a field name followed by any number of accepted values:
//
//	DBHost string `validate:"required_unless_oneof=DBDriver sqlite sqlite3"`
func requiredUnlessOneOf(fl validator.FieldLevel) bool {
	params := strings.Fields(fl.Param())
	if len(params) < 3 {
		panic(fmt.Sprintf(
			"required_unless_oneof on %s needs a field name and at least two accepted values",
			fl.FieldName(),
		))
	}
	other, _, _, found := fl.GetStructFieldOKAdvanced2(fl.Parent(), params[0])
	if found {
		value := fmt.Sprint(other.Interface())
		for _, accepted := range params[1:] {
			if value == accepted {
				return true
			}
		}
	}
	return fieldHasValue(fl.Field())
}

// fieldHasValue mirrors the required rule's notion of presence: a nil-able value
// counts when non-nil, a string when non-empty, and so on. IsZero panics on an
// invalid value, so guard it.
func fieldHasValue(field reflect.Value) bool {
	return field.IsValid() && !field.IsZero()
}

// sensitiveFragments are matched as case-insensitive substrings of the struct
// field name. They cover the names that actually carry credentials while
// avoiding over-broad tokens: a bare "key" would redact SortKey/Mapping and a
// bare "pin" would redact Mapping, so both are deliberately absent.
var sensitiveFragments = []string{
	"password", "passwd", "passphrase", "secret", "token",
	"apikey", "api_key", "privatekey", "private_key",
	"accesskey", "access_key", "salt", "credential",
	"authorization", "cookie", "connstring", "connection_string", "dsn",
}

// isSensitive reports whether a field name carries a credential whose value
// must never be echoed into an error message. Validation errors are routinely
// returned verbatim to HTTP clients (see fext.Fail handlers), so echoing the
// offending value would leak plaintext passwords, secrets and tokens.
func isSensitive(field string) bool {
	l := strings.ToLower(field)
	for _, p := range sensitiveFragments {
		if strings.Contains(l, p) {
			return true
		}
	}
	// Suffix/other forms that must not match in the middle of a word: a
	// Passport field is not a password, while Pwd always is.
	return strings.HasSuffix(l, "pwd") ||
		strings.HasSuffix(l, "hash") ||
		strings.Contains(l, "otp") ||
		strings.Contains(l, "cvv")
}

// redact returns a placeholder for sensitive field names and the original value
// otherwise.
func redact(field, value string) string {
	if value == "" {
		return ""
	}
	if isSensitive(field) {
		return "***"
	}
	return value
}

// FieldError describes a single failed validation without exposing the value.
type FieldError struct {
	Field string // struct field name
	Tag   string // validation tag that failed (e.g. "required", "min")
	Param string // tag parameter (e.g. "4" for min=4)
}

// String renders the error in the historical "[Field:value]:[tag-param]" shape
// with sensitive values redacted.
func (e FieldError) String() string {
	return fmt.Sprintf("[%s]:[%s]", e.Field, joinTag(e.Tag, e.Param))
}

func joinTag(tag, param string) string {
	if param == "" {
		return tag
	}
	return tag + "-" + param
}

// Errors validates a struct and returns structured field errors. An optional
// nameTag selects the struct tag reported as Field (e.g. "cfg" so errors name a
// configuration key); untagged fields keep the Go field name. Unlike Struct it
// never includes field values, so it is safe to serialise directly into an API
// response. A non-validation error is returned as a single FieldError whose
// Field is empty and whose Tag carries the message.
func Errors(data any, nameTag ...string) ([]FieldError, error) {
	err := validatorFor(slice.Defu("", nameTag)).Struct(data)
	if err == nil {
		return nil, nil
	}

	var vErrs validator.ValidationErrors
	if !errors.As(err, &vErrs) {
		return nil, err
	}

	out := make([]FieldError, 0, len(vErrs))
	for _, e := range vErrs {
		out = append(out, FieldError{Field: e.Field(), Tag: e.Tag(), Param: e.Param()})
	}
	return out, nil
}

// Struct validates a struct's exported fields based on their 'validate' tags.
// An optional nameTag selects the struct tag reported as the field name (e.g.
// "cfg" so errors name a configuration key); untagged fields keep the Go field
// name. If validation fails, it returns a formatted error string containing the
// field name, the actual value (redacted for sensitive names, including tag
// values such as "db.password"), and the failed validation tag/parameter.
func Struct(data any, nameTag ...string) error {
	errs := validatorFor(slice.Defu("", nameTag)).Struct(data)
	if errs == nil {
		return nil
	}

	vErrs, ok := errs.(validator.ValidationErrors)
	if !ok {
		return errs
	}

	results := make([]string, 0, len(vErrs))
	for _, e := range vErrs {
		var b strings.Builder
		param := e.Param()
		field := e.Field()
		tag := e.Tag()
		b.WriteString("[")
		b.WriteString(field)

		if v := fmt.Sprint(e.Value()); v != "" {
			b.WriteString(":")
			b.WriteString(redact(field, v))
		}
		b.WriteString("]:[")
		b.WriteString(joinTag(tag, param))
		b.WriteString("]")
		results = append(results, b.String())
	}

	return errors.New(strings.Join(results, "\n"))
}

// MustStruct validates a struct's exported fields based on their 'validate' tags.
func MustStruct(data any, nameTag ...string) {
	err := Struct(data, nameTag...)
	if err != nil {
		panic(err)
	}
}

// Var validates a single variable against a specific validation tag.
// Example: Var("admin@example.com", "required,email")
func Var(s any, tag string) error {
	return validate.Var(s, tag)
}

// MustVar validates a single variable against a specific validation tag.
func MustVar(s any, tag string) {
	err := Var(s, tag)
	if err != nil {
		panic(err)
	}
}
