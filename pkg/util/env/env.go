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
	"time"
)

var processEnv = NewReader(nil)

// GetEnvAsStringOrFallback returns the env variable for the given key
// and falls back to the given defaultValue if not set
func GetEnvAsStringOrFallback(key, defaultValue string) string {
	return processEnv.String(key, defaultValue)
}

// GetEnvAsIntOrFallback returns the env variable (parsed as integer) for
// the given key and falls back to the given defaultValue if not set
func GetEnvAsIntOrFallback(key string, defaultValue int) (int, error) {
	return processEnv.Int(key, defaultValue)
}

// GetEnvAsFloat64OrFallback returns the env variable (parsed as float64) for
// the given key and falls back to the given defaultValue if not set
func GetEnvAsFloat64OrFallback(key string, defaultValue float64) (float64, error) {
	return processEnv.Float64(key, defaultValue)
}

// GetEnvAsBoolOrFallback returns a parsed boolean or the default when unset or empty.
func GetEnvAsBoolOrFallback(key string, defaultValue bool) (bool, error) {
	return processEnv.Bool(key, defaultValue)
}

// GetEnvAsDurationOrFallback returns a parsed duration or the default when unset or empty.
func GetEnvAsDurationOrFallback(key string, defaultValue time.Duration) (time.Duration, error) {
	return processEnv.Duration(key, defaultValue)
}
