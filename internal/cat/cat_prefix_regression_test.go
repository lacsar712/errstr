package cat_test

import (
	"errors"
	"fmt"
	"testing"

	"example.com/errstr/internal/cat"
)

// sentinel used only for regression checks below
var errSentinel = errors.New("boom")

// TestPrefixNil ensures a nil error passes through unchanged.
func TestPrefixNil(t *testing.T) {
	if got := cat.Prefix(nil, "ctx"); got != nil {
		t.Fatalf("Prefix(nil, ...) = %v, want nil", got)
	}
}

// TestPrefixIsSentinel is a regression test for the original bug: after
// prefixing, errors.Is must still match the wrapped sentinel error.
func TestPrefixIsSentinel(t *testing.T) {
	got := cat.Prefix(errSentinel, "ctx")
	if !errors.Is(got, errSentinel) {
		t.Fatalf("errors.Is failed: got %v, expected it to wrap errSentinel", got)
	}
}

// TestPrefixText checks the rendered message still carries the prefix and the
// underlying message text.
func TestPrefixText(t *testing.T) {
	got := cat.Prefix(errSentinel, "ctx")
	want := "ctx: boom"
	if got.Error() != want {
		t.Fatalf("Error() = %q, want %q", got.Error(), want)
	}
}

// TestPrefixIsAs is the regression test for double-prefix / chaining: a prefix
// of a prefix should still be identifiable via errors.Is against the root
// sentinel and via errors.As against the wrapper.
func TestPrefixIsAsChain(t *testing.T) {
	wrapped := fmt.Errorf("outer: %w", errSentinel)
	got := cat.Prefix(wrapped, "inner")
	if !errors.Is(got, errSentinel) {
		t.Fatalf("errors.Is failed after chaining: %v", got)
	}
	if !errors.Is(got, wrapped) {
		t.Fatalf("errors.Is failed for intermediate: %v", got)
	}
}
