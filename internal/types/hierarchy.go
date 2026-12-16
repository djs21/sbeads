package types

import (
	"fmt"
	"strconv"
	"strings"
)

// MaxHierarchyDepth is the maximum number of dot-separated child segments
// allowed below a root issue ID (root .1 .1.1 .1.1.1).
const MaxHierarchyDepth = 3

// ChildID formats the hierarchical child identifier for parent and sequence n.
func ChildID(parentID string, n int) string {
	return fmt.Sprintf("%s.%d", parentID, n)
}

// ParentID returns the immediate hierarchical parent of id and true when id is
// a valid hierarchical child. Root and malformed IDs return false.
func ParentID(id string) (string, bool) {
	if IsMalformedHierarchyID(id) {
		return "", false
	}
	idx := strings.LastIndex(id, ".")
	if idx <= 0 {
		return "", false
	}
	return id[:idx], true
}

// HierarchyDepth returns the number of dot-separated hierarchy segments in id.
func HierarchyDepth(id string) int {
	return strings.Count(id, ".")
}

// IsMalformedHierarchyID reports whether id has dot-separated hierarchy
// segments that are empty, non-numeric, zero, leading-zero, or deeper than
// MaxHierarchyDepth.
func IsMalformedHierarchyID(id string) bool {
	if !strings.Contains(id, ".") {
		return false
	}
	parts := strings.Split(id, ".")
	if len(parts) < 2 || parts[0] == "" {
		return true
	}
	if len(parts)-1 > MaxHierarchyDepth {
		return true
	}
	for _, seg := range parts[1:] {
		if seg == "" {
			return true
		}
		for i, r := range seg {
			if r < '0' || r > '9' {
				return true
			}
			if i == 0 && r == '0' {
				return true
			}
		}
		n, err := strconv.Atoi(seg)
		if err != nil || n <= 0 {
			return true
		}
	}
	return false
}

// NextChildNumber returns the next direct-child sequence number for parentID
// given existing issue IDs. Grandchildren are ignored.
func NextChildNumber(parentID string, existingIDs []string) int {
	max := 0
	for _, id := range existingIDs {
		p, ok := ParentID(id)
		if !ok || p != parentID {
			continue
		}
		seg := id[strings.LastIndex(id, ".")+1:]
		n, err := strconv.Atoi(seg)
		if err != nil || n <= 0 {
			continue
		}
		if n > max {
			max = n
		}
	}
	return max + 1
}
