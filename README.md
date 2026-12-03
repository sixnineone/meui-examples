# meui-examples

Example applications, render-parity harnesses and developer tools for
[MeUI](https://github.com/sixnineone/meui).

This module is separate from core so `meui` itself has no renderer or SDL
dependency. Everything here may use `meui-gl`, `mobilegles` and `meui-mobile`.

```sh
go run ./examples/dashboard
go run ./cmd/tools/qmlfmt --help
```
