package aoctest

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

type Case[T comparable] struct {
	Name  string
	Input string
	File  string
	Want  T
}

func Run[T comparable](t *testing.T, solve func(string) T, cases []Case[T]) {
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			input := c.Input
			if c.File != "" {
				input = ReadFile(t, c.File)
			}

			if got := solve(input); got != c.Want {
				t.Errorf("got %v, want %v", got, c.Want)
			}
		})
	}
}

func Bench[T any](b *testing.B, solve func(string) T) {
	input := ReadFile(b, "input.txt")

	for b.Loop() {
		solve(input)
	}
}

func ReadFile(tb testing.TB, name string) string {
	tb.Helper()

	path := filepath.Join("testdata", name)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		tb.Skipf("%s not found", path)
	}
	if err != nil {
		tb.Fatal(err)
	}

	return string(data)
}
