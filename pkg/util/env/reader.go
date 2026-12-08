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
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// LookupFunc returns an environment value and whether the key is set.
type LookupFunc func(key string) (string, bool)

// Reader parses environment values using a replaceable lookup function.
// Its zero value reads the process environment. Values are looked up on each call.
type Reader struct {
	lookup LookupFunc
}

// NewReader creates a reader. A nil lookup selects os.LookupEnv.
func NewReader(lookup LookupFunc) *Reader {
	return &Reader{lookup: lookup}
}

func (r *Reader) lookupValue(key string) (string, bool) {
	if r.lookup == nil {
		return os.LookupEnv(key)
	}
	return r.lookup(key)
}

// String returns the fallback when the key is unset or empty.
func (r *Reader) String(key, fallback string) string {
	value, ok := r.lookupValue(key)
	if !ok || value == "" {
		return fallback
	}
	return value
}

// Int parses a decimal integer. Invalid values return the fallback and parsing error.
func (r *Reader) Int(key string, fallback int) (int, error) {
	return parseEnv(r, key, fallback, strconv.Atoi)
}

// Float64 parses a floating-point value, returning the fallback on a parsing error.
func (r *Reader) Float64(key string, fallback float64) (float64, error) {
	return parseEnv(r, key, fallback, func(value string) (float64, error) {
		return strconv.ParseFloat(value, 64)
	})
}

// Bool accepts the boolean spellings supported by strconv.ParseBool.
func (r *Reader) Bool(key string, fallback bool) (bool, error) {
	return parseEnv(r, key, fallback, strconv.ParseBool)
}

// Duration parses a duration with units, such as "250ms" or "2m".
func (r *Reader) Duration(key string, fallback time.Duration) (time.Duration, error) {
	return parseEnv(r, key, fallback, time.ParseDuration)
}

// RequiredString returns an error when a key is unset or empty.
func (r *Reader) RequiredString(key string) (string, error) {
	value, ok := r.lookupValue(key)
	if !ok || value == "" {
		return "", fmt.Errorf("environment variable %q must be set to a non-empty value", key)
	}
	return value, nil
}

// Strings splits a comma-separated value, trims spaces, and discards empty entries.
// Missing or empty values return a copy of the fallback.
func (r *Reader) Strings(key string, fallback []string) []string {
	value, ok := r.lookupValue(key)
	if !ok || value == "" {
		return slices.Clone(fallback)
	}
	result := make([]string, 0)
	for _, entry := range strings.Split(value, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			result = append(result, entry)
		}
	}
	return result
}

func parseEnv[T any](r *Reader, key string, fallback T, parse func(string) (T, error)) (T, error) {
	value, ok := r.lookupValue(key)
	if !ok || value == "" {
		return fallback, nil
	}
	parsed, err := parse(value)
	if err != nil {
		return fallback, err
	}
	return parsed, nil
}
