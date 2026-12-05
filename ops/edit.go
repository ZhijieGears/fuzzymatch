package ops

import "math/bits"

func trimAffix(a, b []rune) ([]rune, []rune) {
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	return a, b
}

type pattern struct {
	words  int
	ascii1 [128]uint64
	keys1  [128]rune
	bits1  [128]uint64
	ascii  []uint64
	other  map[rune][]uint64
}

func slot(keys *[128]rune, r rune) int {
	i := int(r) * 2654435761 >> 25 & 127
	for keys[i] != 0 && keys[i] != r {
		i = (i + 1) & 127
	}
	return i
}

func (pm *pattern) init(p []rune) {
	w := (len(p) + 63) / 64
	pm.words = w
	if w > 1 {
		pm.ascii = make([]uint64, 128*w)
	}
	for i, r := range p {
		if r < 128 {
			if w == 1 {
				pm.ascii1[r] |= 1 << i
			} else {
				pm.ascii[int(r)*w+i/64] |= 1 << (i % 64)
			}
			continue
		}
		if w == 1 {
			j := slot(&pm.keys1, r)
			pm.keys1[j] = r
			pm.bits1[j] |= 1 << i
			continue
		}
		if pm.other == nil {
			pm.other = map[rune][]uint64{}
		}
		v, ok := pm.other[r]
		if !ok {
			v = make([]uint64, w)
			pm.other[r] = v
		}
		v[i/64] |= 1 << (i % 64)
	}
}

func (pm *pattern) clear(p []rune) {
	if pm.words != 1 {
		*pm = pattern{}
		return
	}
	other := false
	for _, r := range p {
		if r < 128 {
			pm.ascii1[r] = 0
		} else {
			other = true
		}
	}
	if other {
		pm.keys1, pm.bits1 = [128]rune{}, [128]uint64{}
	}
	pm.words = 0
}

var noBits [8]uint64

func (pm *pattern) get(r rune) []uint64 {
	if r >= 0 && r < 128 {
		return pm.ascii[int(r)*pm.words : int(r+1)*pm.words]
	}
	if v, ok := pm.other[r]; ok {
		return v
	}
	return noBits[:pm.words]
}

func (pm *pattern) get1(r rune) uint64 {
	if r >= 0 && r < 128 {
		return pm.ascii1[r]
	}
	return pm.bits1[slot(&pm.keys1, r)]
}

func (pm *pattern) has(r rune) bool {
	if pm.words == 1 {
		return pm.get1(r) != 0
	}
	for _, x := range pm.get(r) {
		if x != 0 {
			return true
		}
	}
	return false
}

// levenshtein is the distance between the pattern's string, of length n, and t, by the bit-vector algorithm of
// Myers (1999); over 64 symbols the words of the column are chained by the horizontal carries as in Hyyrö (2003),
// "A bit-vector algorithm for computing Levenshtein and Damerau edit distances", and in RapidFuzz 3.14's
// levenshtein_myers1999_block.
func (pm *pattern) levenshtein(n int, t []rune) int {
	if n == 0 {
		return len(t)
	}
	if pm.words == 1 {
		vp, vn := ^uint64(0), uint64(0)
		last := uint64(1) << (n - 1)
		d := n
		for _, r := range t {
			eq := pm.get1(r)
			d0 := (((eq & vp) + vp) ^ vp) | eq | vn
			hp := vn | ^(d0 | vp)
			hn := vp & d0
			if hp&last != 0 {
				d++
			}
			if hn&last != 0 {
				d--
			}
			hp = hp<<1 | 1
			hn <<= 1
			vp = hn | ^(d0 | hp)
			vn = hp & d0
		}
		return d
	}
	w := pm.words
	vp, vn := make([]uint64, w), make([]uint64, w)
	for i := range vp {
		vp[i] = ^uint64(0)
	}
	last := uint64(1) << ((n - 1) % 64)
	d := n
	for _, r := range t {
		eqs := pm.get(r)
		hpCarry, hnCarry := uint64(1), uint64(0)
		for i := range w {
			x := eqs[i] | hnCarry
			d0 := (((x & vp[i]) + vp[i]) ^ vp[i]) | x | vn[i]
			hp := vn[i] | ^(d0 | vp[i])
			hn := vp[i] & d0
			hpIn, hnIn := hpCarry, hnCarry
			if i < w-1 {
				hpCarry, hnCarry = hp>>63, hn>>63
			} else {
				hpCarry, hnCarry = b2u(hp&last != 0), b2u(hn&last != 0)
			}
			hp = hp<<1 | hpIn
			hn = hn<<1 | hnIn
			vp[i] = hn | ^(d0 | hp)
			vn[i] = hp & d0
		}
		d += int(hpCarry) - int(hnCarry)
	}
	return d
}

func b2u(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

// lcsLen is the length of the longest common subsequence of the pattern's string, of length n, and t, by the
// bit-parallel algorithm of Hyyrö (2004), "Bit-parallel LCS-length computation revisited".
func (pm *pattern) lcsLen(n int, t []rune) int {
	if n == 0 || len(t) == 0 {
		return 0
	}
	if pm.words == 1 {
		s := ^uint64(0)
		for _, r := range t {
			u := s & pm.get1(r)
			s = (s + u) | (s - u)
		}
		return bits.OnesCount64(^s & (^uint64(0) >> (64 - n)))
	}
	s := make([]uint64, pm.words)
	for i := range s {
		s[i] = ^uint64(0)
	}
	for _, r := range t {
		m := pm.get(r)
		var carry uint64
		for i, x := range s {
			u := x & m[i]
			var sum uint64
			sum, carry = bits.Add64(x, u, carry)
			s[i] = sum | (x - u)
		}
	}
	lcs := 0
	for i, x := range s {
		bitsIn := 64
		if i == len(s)-1 && n%64 != 0 {
			bitsIn = n % 64
		}
		lcs += bits.OnesCount64(^x & (^uint64(0) >> (64 - bitsIn)))
	}
	return lcs
}

func lcsLen(a, b []rune) int {
	trimmed := len(a)
	a, b = trimAffix(a, b)
	affix := trimmed - len(a)
	if len(a) > len(b) {
		a, b = b, a
	}
	var pm pattern
	pm.init(a)
	return affix + pm.lcsLen(len(a), b)
}

func indel(a, b []rune) int { return len(a) + len(b) - 2*lcsLen(a, b) }

// levenshtein uses the bit-vector algorithm of Myers (1999) as Hyyrö (2001) states it when the shorter string has
// at most 64 symbols, otherwise one row of the dynamic programme.
func levenshtein(a, b []rune) int {
	a, b = trimAffix(a, b)
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(a) == 0 {
		return len(b)
	}
	if len(a) <= 64 {
		var pm pattern
		pm.init(a)
		vp, vn := ^uint64(0), uint64(0)
		last := uint64(1) << (len(a) - 1)
		d := len(a)
		for _, r := range b {
			eq := pm.get1(r)
			d0 := (((eq & vp) + vp) ^ vp) | eq | vn
			hp := vn | ^(d0 | vp)
			hn := vp & d0
			if hp&last != 0 {
				d++
			}
			if hn&last != 0 {
				d--
			}
			hp = hp<<1 | 1
			hn <<= 1
			vp = hn | ^(d0 | hp)
			vn = hp & d0
		}
		return d
	}
	row := make([]int, len(a)+1)
	for i := range row {
		row[i] = i
	}
	for j, rb := range b {
		diag := row[0]
		row[0] = j + 1
		for i, ra := range a {
			up := row[i+1]
			cost := diag
			if ra != rb {
				cost = min(diag, up, row[i]) + 1
			}
			row[i+1] = cost
			diag = up
		}
	}
	return row[len(a)]
}

func osa(a, b []rune) int {
	a, b = trimAffix(a, b)
	if len(a) == 0 || len(b) == 0 {
		return len(a) + len(b)
	}
	prev2 := make([]int, len(b)+1)
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			v := min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				v = min(v, prev2[j-2]+1)
			}
			cur[j] = v
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[len(b)]
}

// damerau is the unrestricted Damerau-Levenshtein distance by the algorithm of Lowrance and Wagner (1975).
func damerau(a, b []rune) int {
	a, b = trimAffix(a, b)
	if len(a) == 0 || len(b) == 0 {
		return len(a) + len(b)
	}
	n, m := len(a), len(b)
	w := m + 2
	d := make([]int, (n+2)*w)
	inf := n + m
	d[0] = inf
	for i := 0; i <= n; i++ {
		d[(i+1)*w] = inf
		d[(i+1)*w+1] = i
	}
	for j := 0; j <= m; j++ {
		d[j+1] = inf
		d[w+j+1] = j
	}
	last := map[rune]int{}
	for i := 1; i <= n; i++ {
		db := 0
		for j := 1; j <= m; j++ {
			i1 := last[b[j-1]]
			j1 := db
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
				db = j
			}
			d[(i+1)*w+j+1] = min(
				d[i*w+j]+cost,
				d[(i+1)*w+j]+1,
				d[i*w+j+1]+1,
				d[i1*w+j1]+(i-i1-1)+1+(j-j1-1),
			)
		}
		last[a[i-1]] = i
	}
	return d[(n+1)*w+m+1]
}

func hamming(a, b []rune) int {
	d := max(len(a), len(b)) - min(len(a), len(b))
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			d++
		}
	}
	return d
}
