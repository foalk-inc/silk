# TypeScript's compiler, copied

The packages here are typescript-go's (`github.com/microsoft/typescript-go`, Apache-2.0, see `LICENSE` and `NOTICE.txt`), at the module version in `VERSION`, without tests and with their imports rewritten to this directory. Only those udonels (`cmd/udonels`) needs are kept: udone itself imports none of them.

They are generated. Do not edit them; refresh them from the root of udone's module:

```sh
go run ./internal/tsgo/sync                      # again at VERSION
go run ./internal/tsgo/sync -version <version>   # at another version, recorded in VERSION
```
