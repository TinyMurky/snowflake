package snowflake

import (
	"reflect"
	"testing"
)

// AssertError test error not be nil
func AssertError(t testing.TB, err error) {
	t.Helper()

	if err == nil {
		t.Error("expect error, got nil")
	}
}

// AssertNoError test error to be nil
func AssertNoError(t testing.TB, err error) {
	t.Helper()

	if err != nil {
		t.Errorf("expect no error, got %s", err.Error())
	}
}

// AssertEqual use deep reflect to
func AssertEqual[T any](t testing.TB, got, want T) {
	t.Helper()

	if !reflect.DeepEqual(got, want) {
		t.Errorf("expect %+v, got %+v", want, got)
	}
}
