// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"reflect"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestApi(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Api Suite")
}

// requestBody extracts the unexported body pointer of a generated request builder.
func requestBody[T any](req any, field string) (T, bool) {
	var zero T
	f := reflect.ValueOf(req).FieldByName(field)
	if !f.IsValid() || f.IsNil() {
		return zero, false
	}
	return reflect.NewAt(f.Type().Elem(), f.UnsafePointer()).Elem().Interface().(T), true
}
