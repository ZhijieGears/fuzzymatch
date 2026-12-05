package ops

import (
	_ "embed"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// dmrules.txt is the rules file of Apache Commons Codec 1.23.0
// (src/main/resources/org/apache/commons/codec/language/dmrules.txt), unchanged.
//
//go:embed dmrules.txt
var dmRulesFile string

type dmRule struct {
	pattern                     string
	runes                       int
	atStart, beforeVowel, other []string
}

var dm struct {
	once  sync.Once
	rules map[rune][]dmRule
	folds map[rune]rune
}

func LoadDaitchMokotoff() { dmTables() }

func dmTables() (map[rune][]dmRule, map[rune]rune) {
	dm.once.Do(func() { dm.rules, dm.folds = parseDMRules(dmRulesFile) })
	return dm.rules, dm.folds
}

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
		r := dmRule{
			unq(f[0]), utf8.RuneCountInString(unq(f[0])),
			strings.Split(unq(f[1]), "|"), strings.Split(unq(f[2]), "|"), strings.Split(unq(f[3]), "|"),
		}
		k := []rune(r.pattern)[0]
		rules[k] = append(rules[k], r)
	}
	for k := range rules {
		slices.SortStableFunc(rules[k], func(a, b dmRule) int { return b.runes - a.runes })
	}
	return rules, folds
}

type dmBranch struct {
	code    [6]byte
	n       int
	last    string
	hasLast bool
}

func (b *dmBranch) add(rep string, force bool) {
	if (!b.hasLast || !strings.HasSuffix(b.last, rep) || force) && b.n < 6 {
		b.n += copy(b.code[b.n:], rep)
	}
	b.last, b.hasLast = rep, true
}

func daitchMokotoff(value string) []string {
	dmRules, dmFolds := dmTables()
	var buf [64]rune
	in := buf[:0]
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
	text := string(in)
	offsets := make([]int, 0, len(in))
	for o := range text {
		offsets = append(offsets, o)
	}
	branches := []dmBranch{{}}
	var next []dmBranch
	var last rune
	for i := 0; i < len(in); i++ {
		c := in[i]
		rules, ok := dmRules[c]
		if !ok {
			continue
		}
		ctx := text[offsets[i]:]
		for _, rule := range rules {
			if !strings.HasPrefix(ctx, rule.pattern) {
				continue
			}
			n := rule.runes
			reps := rule.other
			switch {
			case last == 0:
				reps = rule.atStart
			case n < len(in)-i && strings.ContainsRune("aeiou", in[i+n]):
				reps = rule.beforeVowel
			}
			force := last == 'm' && c == 'n' || last == 'n' && c == 'm'
			next = next[:0]
			for _, b := range branches {
				for _, rep := range reps {
					nb := b
					nb.add(rep, force)
					if !slices.ContainsFunc(next, func(x dmBranch) bool { return x.code == nb.code && x.n == nb.n }) {
						next = append(next, nb)
					}
				}
			}
			branches, next = next, branches
			i += n - 1
			break
		}
		last = c
	}
	out := make([]string, 0, len(branches))
	for _, b := range branches {
		code := b.code
		for j := b.n; j < 6; j++ {
			code[j] = '0'
		}
		if s := string(code[:]); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}
