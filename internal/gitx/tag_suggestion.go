package gitx

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var versionTag = regexp.MustCompile(`^((?:[A-Za-z][A-Za-z0-9_./-]*[/_-])?[vV]?)([0-9]+(?:\.[0-9]+){1,3})(?:(-[A-Za-z]+[.-]?)([0-9]+))?$`)

// SuggestTag advances the highest version in the most common recognizable
// series. Unrelated names, tied series, and unsupported formats are ignored.
// A numbered prerelease series is continued only if it is the chosen series.
func SuggestTag(names []string) string {
	type series struct {
		prefix, suffix string
		parts          int
	}
	type version struct {
		raw    []string
		number []uint64
		count  int
	}
	groups := make(map[series]version)
	seen := make(map[string]bool)
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		m := versionTag.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		raw := strings.Split(m[2], ".")
		key := series{m[1], m[3], len(raw)}
		if m[4] != "" {
			raw = append(raw, m[4])
		}
		num := make([]uint64, len(raw))
		valid := true
		for i, part := range raw {
			n, err := strconv.ParseUint(part, 10, 64)
			if err != nil {
				valid = false
				break
			}
			num[i] = n
		}
		if !valid {
			continue
		}
		top := groups[key]
		top.count++
		if cmp := slices.Compare(num, top.number); cmp > 0 || (cmp == 0 && slices.Compare(raw, top.raw) > 0) {
			top.raw, top.number = raw, num
		}
		groups[key] = top
	}
	var key series
	var best version
	tie := false
	for k, v := range groups {
		if v.count > best.count {
			key, best, tie = k, v, false
		} else if v.count == best.count {
			tie = true
		}
	}
	if tie || best.count == 0 {
		return ""
	}
	last := len(best.raw) - 1
	if best.number[last] == math.MaxUint64 {
		return ""
	}
	width := 0
	if len(best.raw[last]) > 1 && best.raw[last][0] == '0' {
		width = len(best.raw[last])
	}
	best.raw[last] = fmt.Sprintf("%0*d", width, best.number[last]+1)
	next := key.prefix + strings.Join(best.raw[:key.parts], ".")
	if key.suffix != "" {
		// Do not suggest another prerelease for an already released version.
		if seen[next] {
			return ""
		}
		next += key.suffix + best.raw[last]
	}
	if seen[next] {
		return ""
	}
	return next
}
