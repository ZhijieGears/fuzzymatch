package ops

import (
	_ "embed"
	"slices"
	"strings"
	"unicode"
)

// dmrules.txt is the rules file of Apache Commons Codec 1.23.0
// (src/main/resources/org/apache/commons/codec/language/dmrules.txt), unchanged.
//
//go:embed dmrules.txt
var dmRulesFile string

type dmRule struct {
	pattern                     string
	atStart, beforeVowel, other []string
}

var dmRules, dmFolds = parseDMRules(dmRulesFile)

func parseDMRules(text string) (map[rune][]dmRule, map[rune]rune) {
	rules, folds := map[rune][]dmRule{}, map[rune]rune{}
	inComment := false
	for _, line := range strings.Split(text, "\n") {
		if inComment {
			if strings.HasSuffix(line, "*/") {
				inComment = false
			}
			continue
		}
		if strings.HasPrefix(line, "/*") {
			inComment = true
			continue
		}
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if l, r, ok := strings.Cut(line, "="); ok {
			folds[[]rune(l)[0]] = []rune(r)[0]
			continue
		}
		f := strings.Fields(line)
		unq := func(s string) string { return strings.TrimSuffix(strings.TrimPrefix(s, `"`), `"`) }
		r := dmRule{unq(f[0]), strings.Split(unq(f[1]), "|"), strings.Split(unq(f[2]), "|"), strings.Split(unq(f[3]), "|")}
		k := []rune(r.pattern)[0]
		rules[k] = append(rules[k], r)
	}
	for k := range rules {
		slices.SortStableFunc(rules[k], func(a, b dmRule) int { return len([]rune(b.pattern)) - len([]rune(a.pattern)) })
	}
	return rules, folds
}

type dmBranch struct {
	code []byte
	last *string
}

func (b *dmBranch) add(rep string, force bool) {
	if (b.last == nil || !strings.HasSuffix(*b.last, rep) || force) && len(b.code) < 6 {
		b.code = append(b.code, rep...)
		b.code = b.code[:min(6, len(b.code))]
	}
	b.last = &rep
}

func daitchMokotoff(value string) []string {
	var in []rune
	for _, r := range value {
		if !unicode.IsLetter(r) {
			continue
		}
		r = unicode.ToLower(r)
		if f, ok := dmFolds[r]; ok {
			r = f
		}
		in = append(in, r)
	}
	if len(in) == 0 {
		return nil
	}
	branches := []*dmBranch{{}}
	var last rune
	for i := 0; i < len(in); i++ {
		c := in[i]
		rules, ok := dmRules[c]
		if !ok {
			continue
		}
		ctx := string(in[i:])
		for _, rule := range rules {
			if !strings.HasPrefix(ctx, rule.pattern) {
				continue
			}
			n := len([]rune(rule.pattern))
			reps := rule.other
			switch {
			case last == 0:
				reps = rule.atStart
			case n < len(in)-i && strings.ContainsRune("aeiou", in[i+n]):
				reps = rule.beforeVowel
			}
			force := last == 'm' && c == 'n' || last == 'n' && c == 'm'
			var next []*dmBranch
			for _, b := range branches {
				for _, rep := range reps {
					nb := b
					if len(reps) > 1 {
						nb = &dmBranch{code: slices.Clone(b.code), last: b.last}
					}
					nb.add(rep, force)
					if !slices.ContainsFunc(next, func(x *dmBranch) bool { return string(x.code) == string(nb.code) }) {
						next = append(next, nb)
					}
				}
			}
			branches = next
			i += n - 1
			break
		}
		last = c
	}
	var out []string
	for _, b := range branches {
		code := string(b.code) + strings.Repeat("0", 6-len(b.code))
		if !slices.Contains(out, code) {
			out = append(out, code)
		}
	}
	return out
}
