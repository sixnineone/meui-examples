# meui-examples

Example applications, render-parity harnesses and developer tools for
[MeUI](https://github.com/sixnineone/meui).

This module is separate from core so `meui` itself has no renderer or SDL
dependency. Examples use `meui-gl` (SDL3 + OpenGL), `meui-mobile`, and may use
`meui-render-sdlgpu` for Vulkan/Metal/D3D12 experiments.

```sh
go run ./examples/dashboard
go run ./cmd/tools/qmlfmt --help
```

`meui-render-sdlgpu` has its own demos:

```sh
go run github.com/sixnineone/meui-render-sdlgpu/cmd/canvas-demo -frames 3
go run github.com/sixnineone/meui-render-sdlgpu/cmd/sdlgpu-demo
```
