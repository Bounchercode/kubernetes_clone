/*
Copyright 2016 The Kubernetes Authors.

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

package tail

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadAtMost(t *testing.T) {
	file, err := os.CreateTemp("", "TestFileReadAtMost")
	if err != nil {
		t.Fatalf("unable to create temp file")
	}
	defer os.Remove(file.Name())

	line := strings.Repeat("a", blockSize)
	testBytes := []byte(line + "\n" +
		line + "\n" +
		line + "\n" +
		line + "\n" +
		line[blockSize/2:]) // incomplete line

	file.Write(testBytes)
	testCases := []struct {
		name          string
		max           int64
		longerThanMax bool
		expected      string
	}{
		{
			name:          "the max is negative",
			max:           -1,
			longerThanMax: true,
			expected:      "",
		},
		{
			name:          "the max is zero",
			max:           0,
			longerThanMax: true,
			expected:      "",
		},
		{
			name:          "the file length is longer than max",
			max:           1,
			longerThanMax: true,
			expected:      "a",
		},
		{
			name:          "the file length is longer than max and contains newlines",
			max:           blockSize,
			longerThanMax: true,
			expected:      strings.Repeat("a", blockSize/2-1) + "\n" + strings.Repeat("a", blockSize/2),
		},
		{
			name:          "the max is longer than file length ",
			max:           4613,
			longerThanMax: false,
			expected:      string(testBytes),
		},
	}

	for _, test := range testCases {
		readAtMostBytes, longerThanMax, err := ReadAtMost(file.Name(), test.max)
		if err != nil {
			t.Fatalf("Unexpected failure %v", err)
		}
		if test.longerThanMax != longerThanMax {
			t.Fatalf("Unexpected result on whether the file length longer than the max, want: %t, got: %t", test.longerThanMax, longerThanMax)
		}
		if test.expected != string(readAtMostBytes) {
			t.Fatalf("Unexpected most max bytes, want: %s, got: %s", test.expected, readAtMostBytes)
		}
	}
}

func TestReadAtMostGrowingFile(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "termination-log"))
	if err != nil {
		t.Fatalf("create termination log: %v", err)
	}
	defer file.Close()
	if _, err := file.WriteString(strings.Repeat("a", 2*blockSize)); err != nil {
		t.Fatalf("write initial termination log: %v", err)
	}

	// Append after seeking to reproduce growth during a read without relying on timing.
	growingFile := &appendOnSeekFile{File: file, data: []byte(strings.Repeat("b", 2*blockSize))}
	data, longerThanMax, err := readAtMost(growingFile, blockSize)
	if err != nil {
		t.Fatalf("read growing termination log: %v", err)
	}
	if len(data) != blockSize {
		t.Fatalf("expected %d bytes, got %d", blockSize, len(data))
	}
	if string(data) != strings.Repeat("a", blockSize) {
		t.Fatalf("expected the original file tail, got %q", data)
	}
	if !longerThanMax {
		t.Fatal("expected the file to be reported as longer than the limit")
	}
}

type appendOnSeekFile struct {
	*os.File
	data []byte
}

func (f *appendOnSeekFile) Seek(offset int64, whence int) (int64, error) {
	position, err := f.File.Seek(offset, whence)
	if err != nil {
		return position, err
	}
	info, err := f.File.Stat()
	if err != nil {
		return position, err
	}
	_, err = f.File.WriteAt(f.data, info.Size())
	return position, err
}
