/*
Copyright The Kubernetes Authors.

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
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestReaderTypedValues(t *testing.T) {
	values := map[string]string{
		"STRING": "hello", "INT": "42", "FLOAT": "1.25",
		"BOOL": "true", "DURATION": "250ms", "EMPTY": "", "INVALID": "invalid",
	}
	r := NewReader(func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	})
	tests := []struct {
		name    string
		read    func() (any, error)
		want    any
		wantErr bool
	}{
		{"string", func() (any, error) { return r.String("STRING", "fallback"), nil }, "hello", false},
		{"missing string", func() (any, error) { return r.String("MISSING", "fallback"), nil }, "fallback", false},
		{"empty string", func() (any, error) { return r.String("EMPTY", "fallback"), nil }, "fallback", false},
		{"integer", func() (any, error) { return r.Int("INT", 7) }, 42, false},
		{"missing integer", func() (any, error) { return r.Int("MISSING", 7) }, 7, false},
		{"empty integer", func() (any, error) { return r.Int("EMPTY", 7) }, 7, false},
		{"invalid integer", func() (any, error) { return r.Int("INVALID", 7) }, 7, true},
		{"float", func() (any, error) { return r.Float64("FLOAT", 2.5) }, 1.25, false},
		{"missing float", func() (any, error) { return r.Float64("MISSING", 2.5) }, 2.5, false},
		{"empty float", func() (any, error) { return r.Float64("EMPTY", 2.5) }, 2.5, false},
		{"invalid float", func() (any, error) { return r.Float64("INVALID", 2.5) }, 2.5, true},
		{"boolean", func() (any, error) { return r.Bool("BOOL", false) }, true, false},
		{"missing boolean", func() (any, error) { return r.Bool("MISSING", true) }, true, false},
		{"empty boolean", func() (any, error) { return r.Bool("EMPTY", true) }, true, false},
		{"invalid boolean", func() (any, error) { return r.Bool("INVALID", true) }, true, true},
		{"duration", func() (any, error) { return r.Duration("DURATION", time.Second) }, 250 * time.Millisecond, false},
		{"missing duration", func() (any, error) { return r.Duration("MISSING", time.Second) }, time.Second, false},
		{"empty duration", func() (any, error) { return r.Duration("EMPTY", time.Second) }, time.Second, false},
		{"invalid duration", func() (any, error) { return r.Duration("INVALID", time.Second) }, time.Second, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.read()
			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error=%t, got %v", tt.wantErr, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestReaderUsesCurrentEnvironment(t *testing.T) {
	const key = "KUBE_ENV_READER_TEST"
	for _, r := range []*Reader{NewReader(nil), {}} {
		t.Setenv(key, "first")
		if got := r.String(key, "fallback"); got != "first" {
			t.Fatalf("expected first, got %q", got)
		}
		t.Setenv(key, "second")
		if got := r.String(key, "fallback"); got != "second" {
			t.Fatalf("expected second, got %q", got)
		}
	}
}

func TestReaderRequiredString(t *testing.T) {
	for _, value := range []string{"", "configured"} {
		for _, present := range []bool{false, true} {
			t.Run(value+"/present="+strconv.FormatBool(present), func(t *testing.T) {
				r := NewReader(func(string) (string, bool) { return value, present })
				got, err := r.RequiredString("REQUIRED_KEY")
				if !present || value == "" {
					if err == nil || !strings.Contains(err.Error(), "REQUIRED_KEY") || got != "" {
						t.Fatalf("expected a named validation error, got value=%q error=%v", got, err)
					}
				} else if err != nil || got != value {
					t.Fatalf("expected %q, got value=%q error=%v", value, got, err)
				}
			})
		}
	}
}

func TestReaderStrings(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		present bool
		want    []string
	}{
		{"missing", "", false, []string{"fallback"}},
		{"empty", "", true, []string{"fallback"}},
		{"trim and skip blanks", " alpha, ,beta ,", true, []string{"alpha", "beta"}},
		{"only blanks", " , , ", true, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReader(func(string) (string, bool) { return tt.value, tt.present })
			fallback := []string{"fallback"}
			got := r.Strings("LIST", fallback)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
			if len(got) > 0 {
				got[0] = "changed"
			}
			if fallback[0] != "fallback" {
				t.Fatal("changing the result must not modify the fallback")
			}
		})
	}
}
