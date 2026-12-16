package types

import (
	"strings"
	"testing"
)

func TestGenerateID(t *testing.T) {
	id := GenerateID()
	parts := strings.Split(id, "-")
	if len(parts) != 2 {
		t.Fatalf("expected format <prefix>-<hash>, got %s", id)
	}
	if parts[0] != "sbeads" {
		t.Errorf("expected default prefix 'sbeads', got %s", parts[0])
	}
	if len(parts[1]) != 3 {
		t.Errorf("expected 3-character hash, got length %d (%s)", len(parts[1]), parts[1])
	}

	const base36 = "0123456789abcdefghijklmnopqrstuvwxyz"
	for _, ch := range parts[1] {
		if !strings.ContainsRune(base36, ch) {
			t.Errorf("expected base36 character, got %c in %s", ch, parts[1])
		}
	}
}

func TestGenerateIDWithPrefix(t *testing.T) {
	id := GenerateIDWithPrefix("issue")
	if !strings.HasPrefix(id, "issue-") {
		t.Errorf("expected prefix 'issue-', got %s", id)
	}
	hash := strings.TrimPrefix(id, "issue-")
	if len(hash) != 3 {
		t.Errorf("expected 3-character hash, got %s", hash)
	}
}

func TestGenerateID_Randomness(t *testing.T) {
	seen := make(map[string]bool)
	duplicates := 0
	const iterations = 100
	for i := 0; i < iterations; i++ {
		id := GenerateID()
		if seen[id] {
			duplicates++
		}
		seen[id] = true
	}
	// With 46,656 combinations and 100 samples, duplicate count should be low (< 5)
	if duplicates > 5 {
		t.Errorf("too many duplicates (%d) in %d iterations", duplicates, iterations)
	}
}

func TestPriorityConstants(t *testing.T) {
	if PriorityMin != 0 || PriorityMax != 4 || PriorityDefault != 2 {
		t.Fatalf("unexpected priority constants: min=%d max=%d default=%d", PriorityMin, PriorityMax, PriorityDefault)
	}
}

func TestHashLengthForCount(t *testing.T) {
	cases := []struct {
		count int
		want  int
	}{
		{-5, 3}, {0, 3}, {499, 3},
		{500, 4}, {9999, 4},
		{10000, 5}, {199999, 5},
		{200000, 6}, {3999999, 6},
		{4000000, 7}, {79999999, 7},
		{80000000, 8}, {1 << 40, 8},
	}
	for _, tc := range cases {
		if got := HashLengthForCount(tc.count); got != tc.want {
			t.Errorf("HashLengthForCount(%d) = %d, want %d", tc.count, got, tc.want)
		}
	}
	// Monotonic non-decreasing bounds
	prev := MinHashLength
	for n := 0; n <= 100000000; n = n*7 + 1 {
		got := HashLengthForCount(n)
		if got < prev || got < MinHashLength || got > MaxHashLength {
			t.Fatalf("non-monotonic or out-of-bounds length at count=%d: got %d (prev %d)", n, got, prev)
		}
		prev = got
	}
}

func TestGenerateIDWithAdaptiveLength(t *testing.T) {
	for _, length := range []int{3, 4, 5, 6, 7, 8} {
		id := GenerateIDWithPrefixAndLength("proj", length)
		parts := strings.SplitN(id, "-", 2)
		if len(parts) != 2 || parts[0] != "proj" {
			t.Fatalf("unexpected id format: %s", id)
		}
		if len(parts[1]) != length {
			t.Errorf("expected hash length %d, got %d (%s)", length, len(parts[1]), id)
		}
	}
	// Lengths are clamped into 3..8
	if h := strings.SplitN(GenerateIDWithPrefixAndLength("p", 1), "-", 2)[1]; len(h) != MinHashLength {
		t.Errorf("expected clamp to %d, got %d", MinHashLength, len(h))
	}
	if h := strings.SplitN(GenerateIDWithPrefixAndLength("p", 99), "-", 2)[1]; len(h) != MaxHashLength {
		t.Errorf("expected clamp to %d, got %d", MaxHashLength, len(h))
	}
}

func TestNextRetryLength(t *testing.T) {
	if got := NextRetryLength(3, 0); got != 3 {
		t.Errorf("attempt 0 should keep length, got %d", got)
	}
	if got := NextRetryLength(3, 1); got != 4 {
		t.Errorf("attempt 1 should step to 4, got %d", got)
	}
	if got := NextRetryLength(8, 5); got != MaxHashLength {
		t.Errorf("should clamp to max, got %d", got)
	}
	if got := NextRetryLength(3, -1); got != MinHashLength {
		t.Errorf("negative attempt should clamp to min, got %d", got)
	}
}
