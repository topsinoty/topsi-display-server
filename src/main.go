//go:generate go run github.com/topsinoty/topsi-lib/go/cmd/bind
package main

import (
	_ "embed"

	"github.com/topsinoty/topsi-display-server/src/adapters"
	"github.com/topsinoty/topsi-display-server/src/core"
)

//go:embed rules.toml
var rules []byte

func init() {
	authority := adapters.NewAuthority(rules)

	adapters.Export(core.New(adapters.Files{}, adapters.Storage{}, adapters.Presentation{}, authority, adapters.Replier{}))
}

func main() {}
