/*
Copyright 2015 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package env

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetEnvAsStringOrFallback(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"configured", "foo", "foo"},
		{"empty uses fallback", "", "fallback"},
		{"whitespace is preserved", "  foo  ", "  foo  "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const key = "KUBE_ENV_STRING_TEST"
			t.Setenv(key, tt.value)
			assert.Equal(t, tt.want, GetEnvAsStringOrFallback(key, "fallback"))
		})
	}
}

func TestGetEnvAsIntOrFallback(t *testing.T) {
	const expected = 1

	assert := assert.New(t)

	key := "FLOCKER_SET_VAR"
	t.Setenv(key, strconv.Itoa(expected))
	returnVal, _ := GetEnvAsIntOrFallback(key, 1)
	assert.Equal(expected, returnVal)

	key = "FLOCKER_UNSET_VAR"
	returnVal, _ = GetEnvAsIntOrFallback(key, expected)
	assert.Equal(expected, returnVal)

	key = "FLOCKER_SET_VAR"
	t.Setenv(key, "not-an-int")
	returnVal, err := GetEnvAsIntOrFallback(key, 1)
	assert.Equal(expected, returnVal)
	if err == nil {
		t.Error("expected error")
	}
}

func TestGetEnvAsFloat64OrFallback(t *testing.T) {
	const expected = 1.0

	assert := assert.New(t)

	key := "FLOCKER_SET_VAR"
	t.Setenv(key, "1.0")
	returnVal, _ := GetEnvAsFloat64OrFallback(key, 2.0)
	assert.Equal(expected, returnVal)

	key = "FLOCKER_UNSET_VAR"
	returnVal, _ = GetEnvAsFloat64OrFallback(key, 1.0)
	assert.Equal(expected, returnVal)

	key = "FLOCKER_SET_VAR"
	t.Setenv(key, "not-a-float")
	returnVal, err := GetEnvAsFloat64OrFallback(key, 1.0)
	assert.Equal(expected, returnVal)
	assert.EqualError(err, "strconv.ParseFloat: parsing \"not-a-float\": invalid syntax")
}

func TestGetEnvAsBoolOrFallback(t *testing.T) {
	tests := []struct {
		value   string
		want    bool
		wantErr bool
	}{
		{"true", true, false},
		{"false", false, false},
		{"1", true, false},
		{"", true, false},
		{"invalid", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			const key = "KUBE_ENV_BOOL_TEST"
			t.Setenv(key, tt.value)
			got, err := GetEnvAsBoolOrFallback(key, true)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantErr, err != nil)
		})
	}
}

func TestGetEnvAsDurationOrFallback(t *testing.T) {
	tests := []struct {
		value   string
		want    time.Duration
		wantErr bool
	}{
		{"250ms", 250 * time.Millisecond, false},
		{"2m", 2 * time.Minute, false},
		{"", time.Second, false},
		{"10", time.Second, true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			const key = "KUBE_ENV_DURATION_TEST"
			t.Setenv(key, tt.value)
			got, err := GetEnvAsDurationOrFallback(key, time.Second)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantErr, err != nil)
		})
	}
}
