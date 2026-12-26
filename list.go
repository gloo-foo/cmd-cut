package command

import (
	"math"
	"slices"
	"strconv"
	"strings"

	gloo "github.com/gloo-foo/framework"
)

// ErrList is the error of a run whose list is missing or is not valid.
const ErrList gloo.Error = "cut: invalid list"

// list is the text of a list: "N", "N-M", "N-" and "-M" with a comma or a space
// between two of them.
type list string

// position is the place of a part in its line. The first part has position 1.
type position int

// interval is the positions from first through last.
type interval struct{ first, last position }

// intervals is a parsed list.
type intervals []interval

// parse returns the intervals of l, or ErrList.
func (l list) parse() (intervals, error) {
	items := strings.Split(strings.ReplaceAll(string(l), " ", ","), ",")
	parsed := make(intervals, len(items))
	for i, item := range items {
		found, isValid := parseInterval(list(item))
		if !isValid {
			return nil, ErrList.With(nil, "list", string(l))
		}
		parsed[i] = found
	}
	return parsed, nil
}

// contains reports whether p is in one of the intervals.
func (v intervals) contains(p position) bool {
	return slices.ContainsFunc(v, func(i interval) bool { return i.first <= p && p <= i.last })
}

// of returns the parts whose positions are in the intervals, or the other parts
// with a complement.
func (v intervals) of(parts [][]byte, isComplement cutComplementFlag) [][]byte {
	kept := make([][]byte, 0, len(parts))
	for i, part := range parts {
		if v.contains(position(i+1)) != bool(isComplement) {
			kept = append(kept, part)
		}
	}
	return kept
}

// parseInterval parses one item of a list.
func parseInterval(item list) (interval, bool) {
	first, last, isRange := strings.Cut(string(item), "-")
	if !isRange {
		last = first
	}
	if first == "" && last == "" {
		return interval{}, false
	}
	low, isLow := parsePosition(list(first), 1)
	high, isHigh := parsePosition(list(last), math.MaxInt)
	return interval{first: low, last: high}, isLow && isHigh && low <= high
}

// parsePosition parses one end of an interval. An empty text is missing.
func parsePosition(text list, missing position) (position, bool) {
	if text == "" {
		return missing, true
	}
	n, err := strconv.ParseUint(string(text), 10, strconv.IntSize-1)
	return position(n), err == nil && n > 0
}
