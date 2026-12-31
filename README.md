# topsi-display-server

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the display server: it owns the screen and the saved session.

It provides `os.display#Display@0.6.0`, `os.session#Session@0.5.1` and calls `os.files#Files@0.5.0`, `os.presentation#Presentation@0.5.0`, `os.process#Process@0.6.0`, `os.storage#Storage@0.5.0`, `os.policy#Policy@0.6.0`. Those contracts are all it shares with the system, so a module in any language that provides the same ones can take its place.

- `contracts/` holds the Smithy file of every contract it uses. It owns `display.smithy`, `session.smithy`; the others are copies of the released versions, which never change.
- `manifest.toml` says which of them it provides and calls, and what it needs.
- `bindings/` is Go generated from `contracts/` by `scripts/contracts/bind.py` in the system's repository.

Go and [TinyGo](https://tinygo.org) are all it takes:

```sh
go test ./...
tinygo build -target=wasm-unknown -gc=conservative -no-debug -opt=z -o module.wasm .
```

A tag `v<version>` publishes the result as a release, and the system's build makes a component of it.
