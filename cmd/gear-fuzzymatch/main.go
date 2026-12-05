package main

import (
	"fmt"
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/fuzzymatch"
)

var version = "dev"

func main() {
	h, err := fuzzymatch.Handler(fuzzymatch.New())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "fuzzymatch", Version: version, Manifest: fuzzymatch.Manifest, Handler: h,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
