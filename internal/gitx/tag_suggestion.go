package gitx

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var versionTag = regexp.MustCompile(`^((?:[A-Za-z][A-Za-z0-9_./-]*[/_-])?[vV]?)([0-9]+(?:\.[0-9]+){0,3})(?:([-\.][A-Za-z]+)(?:([.-]?)([0-9]+))?)?$`)

type tagSeries struct {
	prefix, suffix string
	parts          int
	numbered       bool
}

type tagVersion struct {
	raw    []string
	number []uint64
}

// SuggestTag follows the recent version changes in the most common series.
func SuggestTag(names []string) string {
	if tags := SuggestTags(names); len(tags) > 0 {
		return tags[0]
	}
	return ""
}

// SuggestTags returns the strongest prediction and at most one recurring
// alternative. Deduplicate tags from releases, local refs and remote refs.
func SuggestTags(names []string) []string {
	groups := make(map[tagSeries][]tagVersion)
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
		key := tagSeries{m[1], m[3] + m[4], len(raw), m[5] != ""}
		if len(raw) == 1 && key.prefix == "" {
			continue // bare numbers can be dates or build IDs
		}
		if key.numbered {
			raw = append(raw, m[5])
		}
		var num []uint64
		for _, part := range raw {
			n, err := strconv.ParseUint(part, 10, 64)
			if err != nil {
				break
			}
			num = append(num, n)
		}
		if len(num) == len(raw) {
			groups[key] = append(groups[key], tagVersion{raw, num})
		}
	}
	var key tagSeries
	var best []tagVersion
	tie := false
	for k, versions := range groups {
		if len(versions) > len(best) {
			key, best, tie = k, versions, false
		} else if len(versions) == len(best) {
			tie = true
		}
	}
	if tie || len(best) == 0 {
		return nil
	}
	slices.SortFunc(best, func(a, b tagVersion) int {
		if cmp := slices.Compare(b.number, a.number); cmp != 0 {
			return cmp
		}
		return slices.Compare(b.raw, a.raw)
	})
	var suggestions []string
	for _, step := range tagSteps(best) {
		if next := key.advance(best[0], step, seen); next != "" {
			suggestions = append(suggestions, next)
		}
	}
	return suggestions
}

func (key tagSeries) advance(top tagVersion, step tagStep, seen map[string]bool) string {
	part := step.part
	if top.number[part] == math.MaxUint64 {
		return ""
	}
	width := 0
	if s := top.raw[part]; len(s) > 1 && s[0] == '0' {
		width = len(s)
	}
	raw := slices.Clone(top.raw)
	raw[part] = fmt.Sprintf("%0*d", width, top.number[part]+1)
	copy(raw[part+1:], step.template.raw[part+1:])
	next := key.prefix + strings.Join(raw[:key.parts], ".")
	if key.suffix != "" {
		if seen[next] {
			return "" // the proposed prerelease is already stable
		}
		next += key.suffix
		if key.numbered {
			next += raw[key.parts]
		}
	}
	if seen[next] {
		return ""
	}
	return next
}

type tagStep struct {
	part, score, count int
	template           tagVersion
}

// Compare adjacent versions newest first. The first changing component is
// the bump, and the values after it show where counters reset. Give newer
// transitions more weight so an older convention can age out.
func tagSteps(versions []tagVersion) []tagStep {
	const window = 8
	var steps []tagStep
	for i := 1; i < len(versions) && i <= window; i++ {
		newer, older := versions[i-1], versions[i]
		for j, n := range newer.number {
			if n == older.number[j] {
				continue
			}
			k := slices.IndexFunc(steps, func(s tagStep) bool { return s.part == j })
			if k == -1 {
				k = len(steps)
				steps = append(steps, tagStep{part: j, template: newer})
			}
			steps[k].score += window + 1 - i
			steps[k].count++
			break
		}
	}
	if len(steps) == 0 {
		return []tagStep{{part: len(versions[0].raw) - 1, template: versions[0]}}
	}
	slices.SortStableFunc(steps, func(a, b tagStep) int { return b.score - a.score })
	if len(steps) > 1 && steps[1].count >= 2 && steps[1].score*2 >= steps[0].score {
		return steps[:2]
	}
	return steps[:1]
}
