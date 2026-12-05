package ops

// The encoders of this file and of metaphone.go, nysiis.go, match_rating.go, cologne.go, caverphone.go,
// double_metaphone.go and daitch_mokotoff.go follow Apache Commons Codec 1.23.0
// (org.apache.commons.codec.language), with their default settings.

const (
	soundexMapping        = "01230120022455012623010202"
	refinedSoundexMapping = "01360240043788015936020505"
)

func soundex(s string) string {
	out := []byte{s[0], '0', '0', '0'}
	n := 1
	last := soundexMapping[s[0]-'A']
	for i := 1; i < len(s) && n < 4; i++ {
		c := s[i]
		if c == ' ' || c == 'H' || c == 'W' {
			continue
		}
		d := soundexMapping[c-'A']
		if d != '0' && d != last {
			out[n] = d
			n++
		}
		last = d
	}
	return string(out)
}

func refinedSoundex(s string) string {
	out := make([]byte, 1, len(s)+1)
	out[0] = s[0]
	var last byte = '*'
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			continue
		}
		d := refinedSoundexMapping[s[i]-'A']
		if d == last {
			continue
		}
		out = append(out, d)
		last = d
	}
	return string(out)
}
