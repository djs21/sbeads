package types

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

// Base36Charset contains 36 alphanumeric characters [0-9a-z] (36^3 = 46,656 combinations)
const Base36Charset = "0123456789abcdefghijklmnopqrstuvwxyz"

// Priority contract aligned with upstream beads P0-P4 (lower number = more urgent).
const (
	PriorityMin     = 0
	PriorityMax     = 4
	PriorityDefault = 2
)

// Hash length bounds for adaptive Base36 identifiers.
const (
	MinHashLength = 3
	MaxHashLength = 8
)

// Issue represents a single issue in the tracker
type Issue struct {
	ID          string
	Title       string
	IssueType   string
	Priority    int
	Description string
	IsBlocked   int
	IsClosed    int
	IsClaimed   int
	Agent       string
	Assignee    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Dependency represents a dependency between issues
type Dependency struct {
	ChildID  string
	ParentID string
}

// Memory is a durable project key/value fact.
type Memory struct {
	Key       string
	Value     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Comment is a note attached to an issue.
type Comment struct {
	ID        string
	IssueID   string
	Author    string
	Body      string
	CreatedAt time.Time
}

// hashLengthThresholds maps maximum issue counts to hash lengths.
// 3 chars cover small repos; each threshold grows the hash up to MaxHashLength.
var hashLengthThresholds = []struct {
	maxCount int
	length   int
}{
	{499, 3},
	{9999, 4},
	{199999, 5},
	{3999999, 6},
	{79999999, 7},
}

// HashLengthForCount returns the adaptive Base36 hash length (3..8) for a
// database holding n issues.
func HashLengthForCount(n int) int {
	if n < 0 {
		n = 0
	}
	for _, t := range hashLengthThresholds {
		if n <= t.maxCount {
			return ClampHashLength(t.length)
		}
	}
	return MaxHashLength
}

// ClampHashLength bounds a requested hash length into MinHashLength..MaxHashLength.
func ClampHashLength(length int) int {
	if length < MinHashLength {
		return MinHashLength
	}
	if length > MaxHashLength {
		return MaxHashLength
	}
	return length
}

// NextRetryLength returns the hash length to use after a collision attempt.
// Length steps up after every second collision, bounded by Min/MaxHashLength.
func NextRetryLength(current, attempt int) int {
	if attempt <= 0 {
		return ClampHashLength(current)
	}
	return ClampHashLength(current + (attempt+1)/2)
}

// GenerateShortHashWithLength generates a cryptographically random Base36 hash
// of the requested length (bounded to 3..8).
func GenerateShortHashWithLength(length int) string {
	length = ClampHashLength(length)
	b := make([]byte, length)
	max := big.NewInt(int64(len(Base36Charset)))
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			b[i] = Base36Charset[i%len(Base36Charset)]
			continue
		}
		b[i] = Base36Charset[n.Int64()]
	}
	return string(b)
}

// GenerateShortHash generates a cryptographically random 3-character Base36 hash
func GenerateShortHash() string {
	return GenerateShortHashWithLength(MinHashLength)
}

// GenerateIDWithPrefixAndLength generates <prefix>-<hash> with an adaptive length.
func GenerateIDWithPrefixAndLength(prefix string, length int) string {
	if prefix == "" {
		prefix = "sbeads"
	}
	return fmt.Sprintf("%s-%s", prefix, GenerateShortHashWithLength(length))
}

// GenerateIDWithPrefix generates an ID formatted as <prefix>-<hash>
func GenerateIDWithPrefix(prefix string) string {
	return GenerateIDWithPrefixAndLength(prefix, MinHashLength)
}

// GenerateID generates a default ID formatted as sbeads-xxx
func GenerateID() string {
	return GenerateIDWithPrefix("sbeads")
}
