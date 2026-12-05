package compare

import (
	"slices"

	dotcypress "github.com/dotcypress/phonetics"
	tilotech "github.com/tilotech/go-phonetics"
	"github.com/xrash/smetrics"
	regis "gopkg.in/Regis24GmbH/go-phonetics.v3"

	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

func algorithms(names ...string) func(map[string]any) bool {
	return func(c map[string]any) bool { return slices.Contains(names, param(c, "algorithm", "")) }
}

func ownPhonetic(c map[string]any) string {
	return encode(ops.Phonetic(gen.PhoneticAlgorithm(param(c, "algorithm", "")), str(c["value"])).Codes)
}

func oneCode(f func(algorithm, value string) (string, bool)) func(c map[string]any) string {
	return func(c map[string]any) string {
		code, ok := f(param(c, "algorithm", ""), str(c["value"]))
		if !ok {
			return "unsupported"
		}
		codes := []string{}
		if code != "" {
			codes = append(codes, code)
		}
		return encode(codes)
	}
}

func dotcypressCode(a, v string) (string, bool) {
	switch a {
	case "soundex":
		return dotcypress.EncodeSoundex(v), true
	case "metaphone":
		return dotcypress.EncodeMetaphone(v), true
	}
	return "", false
}

func tilotechCode(a, v string) (string, bool) {
	switch a {
	case "soundex":
		return tilotech.EncodeSoundex(v), true
	case "metaphone":
		return tilotech.EncodeMetaphone(v), true
	case "cologne":
		return tilotech.EncodeCologne(v), true
	}
	return "", false
}

func smetricsCode(a, v string) (string, bool) { return smetrics.Soundex(v), a == "soundex" }

func regisCode(a, v string) (string, bool) { return regis.NewPhoneticCode(v), a == "cologne" }
