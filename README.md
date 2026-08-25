# blasius-cf

blasius-cf is a flat-plate laminar boundary-layer calculator written in Go. It
implements the Blasius self-similar solution for a zero-pressure-gradient flat
plate and reports the local skin-friction coefficient, the boundary-layer
thickness and the displacement/momentum thicknesses, as well as the whole-plate
average drag coefficient.

The tool is offline and dependency-free (standard library only). It exposes a
resident HTTP API (no web frontend) and a small CLI for single-point checks.

## Model

The Blasius similarity variable is

    eta = y * sqrt(U / (nu * x))

with the wall gradient f''(0) ≈ 0.332. The local Reynolds number is
`Re_x = U * x / nu`. The Blasius correlations used here are:

    c_f   = 0.664 / sqrt(Re_x)          (local skin-friction coefficient)
    delta = 5.0 * x / sqrt(Re_x)        (99% boundary-layer thickness)
    delta* = 1.721 * x / sqrt(Re_x)     (displacement thickness)
    theta  = 0.664 * x / sqrt(Re_x)     (momentum thickness)

The Blasius ratio is pinned: `delta*/theta = 2.5911`, independent of station.
The whole-plate average drag coefficient over one side is

    C_F = 1.328 / sqrt(Re_L)

which is the integral of the local c_f, not the local value itself. These
laminar correlations are valid only while `Re_L` stays at or below the
transition threshold (default `5.0e5`); above it the tool refuses to return a
laminar number and reports that the flow has left the laminar range.

## Packages

- `internal/params` — input/output structs, validation, JSON file loading
- `internal/similarity` — similarity variable, wall gradient f''(0), pinned ratio
- `internal/reynolds` — Re_x and Re_L
- `internal/local` — local c_f and delta, scaling helpers
- `internal/thickness` — displacement/momentum thickness, ratio enforcement
- `internal/threshold` — laminar transition threshold and classification
- `internal/plate` — whole-plate C_F and laminar validity
- `internal/format` — number and table formatting for the CLI
- `internal/api` — resident HTTP API (POST endpoints only)

## CLI

```
blasius-cf local -config example/plate-1m.json    compute local quantities
blasius-cf plate -config example/plate-0.5m.json  compute whole-plate C_F
blasius-cf serve [-addr :8080]                     start resident HTTP API
```

Example:

```
$ go run . local -config example/plate-1m.json
Re_x = 6.667e+05
c_f  = 8.134e-04
delta = 6.124e-03
delta* = 2.107e-03
theta = 8.134e-04
delta*/theta = 2.591e+00
```

## API

- `POST /api/local` with `{"U":10,"nu":1.5e-5,"x":1}` returns `Re_x`, `cf`,
  `delta`, `delta_star`, `theta` and `delta_star_over_theta`.
- `POST /api/plate` with `{"U":10,"nu":1.5e-5,"L":0.5}` returns `Re_L`, `C_F`,
  `laminar` and `transition_threshold`.

Invalid or non-positive inputs return an `error` JSON. When `Re_L` exceeds the
transition threshold, `/api/plate` returns an error instead of a laminar
number.

## Build and test

```
go mod download
go build ./...
go test ./...
go vet ./...
```

The module targets Go 1.21 and builds offline after `go mod download`.
