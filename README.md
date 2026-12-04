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

## Frame benchmark

`cmd/tools/bench` measures scene paint cost through the software device. It
reports p50/p95/p99 frame time and allocations per frame, and writes the same
data as JSON for cross-renderer and cross-framework comparisons.

```sh
go run ./cmd/tools/bench -scene examples/parity/parity.qml -frames 120
go run ./cmd/tools/bench -scene examples/parity/parity.qml -scene examples/mail/mail.qml -json bench.json
```

The software device is deterministic and needs no display. For the real GL
paint path:

```sh
go run ./cmd/tools/bench -backend gl -scene examples/parity/parity.qml -frames 60
```

Compare two runs (fails with exit 1 if p50/p95 regress beyond the threshold):

```sh
go run ./cmd/tools/bench -scene examples/parity/parity.qml -json baseline.json
go run ./cmd/tools/bench -scene examples/parity/parity.qml \
  -baseline baseline.json -max-regression 5
```

`-backend sdlgpu` measures a full clear + paint + present frame through SDL GPU
(Vulkan/Metal/D3D12). It needs a GPU window and includes texture upload and
presentation, so its numbers are not paint-only like GL.

```sh
go run ./cmd/tools/bench -backend sdlgpu \
  -scene examples/parity/parity.qml -frames 60
``` The Flutter Impeller/Skia baseline remains
tracked in [`docs/parity-tasks.md`](https://github.com/sixnineone/meui/blob/main/docs/parity-tasks.md).

## QML preview hot reload

`cmd/tools/qmlpreview` runs a QML scene in a real window and reloads it when the
scene or `resources/` changes:

```sh
go run ./cmd/tools/qmlpreview -w 1280 -h 900 examples/parity/parity.qml
```

This is QML/asset hot reload only: a preview has no application Go behaviour to
preserve. Go-state-preserving reload is a separate task.

`meui-render-sdlgpu` has its own demos:

```sh
go run github.com/sixnineone/meui-render-sdlgpu/cmd/canvas-demo -frames 3
go run github.com/sixnineone/meui-render-sdlgpu/cmd/sdlgpu-demo
```
