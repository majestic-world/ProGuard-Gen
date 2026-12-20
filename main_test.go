package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRunGeneratesEntireSingleLetterDictionary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")
	input := bufio.NewScanner(strings.NewReader("0\n26\n1\n0\n1"))
	var console bytes.Buffer
	if err := run(input, &console, path); err != nil {
		t.Fatal(err)
	}
	for _, message := range []string{
		"Invalid value. Enter a positive integer.",
		"Invalid value. Must be >= 1.",
	} {
		if !strings.Contains(console.String(), message) {
			t.Errorf("console missing %q", message)
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	header, body, ok := strings.Cut(string(data), "\n\n")
	lines := strings.Split(header, "\n")
	if !ok || len(lines) != 4 || lines[3] != "# Words: 26  |  Length: 1-1" {
		t.Fatalf("invalid header: %q", header)
	}
	if strings.IndexFunc(header, func(r rune) bool { return r > 127 }) >= 0 ||
		lines[0] != lines[2] || len(lines[0]) != len(lines[1]) {
		t.Errorf("header frame must be ASCII and aligned: %q", lines[:3])
	}
	var rowSizes []int
	var words []string
	for _, row := range strings.Split(strings.TrimSuffix(body, "\n"), "\n") {
		fields := strings.Split(row, " ")
		rowSizes = append(rowSizes, len(fields))
		words = append(words, fields...)
	}
	if !slices.Equal(rowSizes, []int{10, 10, 6}) {
		t.Errorf("row sizes = %v, want [10 10 6]", rowSizes)
	}
	slices.Sort(words)
	want := strings.Split("abcdefghijklmnopqrstuvwxyz", "")
	if !slices.Equal(words, want) {
		t.Errorf("sorted words = %q, want %q", words, want)
	}
}

func TestRunRejectsImpossibleCountWithoutReplacingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")
	if err := os.WriteFile(path, []byte("existing dictionary"), 0o600); err != nil {
		t.Fatal(err)
	}
	input := bufio.NewScanner(strings.NewReader("1379\n1\n2\n"))
	if err := run(input, io.Discard, path); err == nil || !strings.Contains(err.Error(), "cannot generate 1379 unique words") {
		t.Fatalf("run error = %v, want impossible count error", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "existing dictionary" {
		t.Errorf("existing dictionary overwritten: %q", data)
	}
}

func TestRunStopsOnIncompleteInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")
	input := bufio.NewScanner(strings.NewReader("12\n5\n"))
	if err := run(input, io.Discard, path); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("run error = %v, want unexpected EOF", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("output file should not exist, stat error = %v", err)
	}
}
