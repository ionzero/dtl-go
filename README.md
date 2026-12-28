# DTL for Go

Runs DTL transforms in Go programs, with the DTL core.

```go
engine, err := dtl.New(dtl.WithTimeLimit(time.Second))
total, err := engine.Apply(ctx, order, "(: $price * $quantity :)")
```

`go doc -all` describes everything, and `example_test.go` has more examples.

## Using it

```sh
go get ionzero.com/dtl/v7
```

Programs say `import "ionzero.com/dtl/v7"`, and then `dtl.New()`. The `/v7` is how Go tells
versions apart that do not go together.

This uses cgo, so it needs a C compiler, and Go 1.24 or later. The DTL core comes with
the package, already built, in `lib/`, and becomes part of the program.

It works on Linux with glibc 2.34 or later on x86-64. `link.go` also has ARM and macOS,
which have no library in `lib/` yet. Windows is not there yet. For any other platform,
install `libdtl` and use `-tags dtl_system`.

## Developing and releasing

Everything about the language is in [ionzero/dtl](https://github.com/ionzero/dtl), as are
the issues. Three things here come from it: the libraries, `dtl.h` and `conformance/`.
`update.sh` replaces them. To try a change to the core:

```sh
../dtl/crates/dtl-c/package.sh /tmp/dtl
./update.sh ../dtl /tmp/dtl/*.tar.gz && go test
```

A release has the version of the DTL inside it. After a release of DTL, start *Update DTL*
on the Actions page. It makes a pull request with the libraries for all platforms. Merge
it, and tag it with the same version, such as `v7.0.0`. The pages at `ionzero.com/dtl` and
`ionzero.com/dtl/v7` tell Go where this repository is. Both need this in their `<head>`:

```html
<meta name="go-import" content="ionzero.com/dtl git https://github.com/ionzero/dtl-go">
```

## Good to know

- **Numbers** are exact in DTL, so they come back as `json.Number`. `ApplyTo` puts
  results into your own types.
- **Missing data** gives `dtl.Undefined`, which is not an error.
- **The order of keys**: Go's maps have none, so DTL gets their keys sorted. JSON text
  as `json.RawMessage` keeps its order, both going in and coming out.
- **Stopping**: a run stops when its context is done.
- **Helpers** are added with `Register`, before the engine is first used. They get
  copies of their arguments, so avoid giving them all of a large input.
- **Panics** in a helper come out of `Apply`, as if DTL were not in between.

## Speed

100,000 rows of four fields, on a small server with two cores:

| | Copied in | `HostControl` |
| --- | --- | --- |
| One field of the last row | 300 ms | 0.007 ms |
| Test one field of every row | 380 ms | 540 ms |

A `dtl.Value` is only copied once: with one, the second line takes 82 ms. A small
transform takes about 4 microseconds.

## Source files

| File | Job |
| --- | --- |
| `dtl.go`, `option.go`, `validate.go` | The engine, its options, and checking transforms |
| `value.go`, `errors.go` | `Value`, `Undefined`, kinds and errors |
| `encode.go` | Go data to DTL |
| `decode.go` | DTL to Go data |
| `helper.go` | Helpers written in Go |
| `host.go` | Input that stays in Go |
| `run.go` | One run: its options, stopping, panics |
| `callbacks.go` | What the core calls while a transform runs |
| `bridge.c`, `bridge.h` | The C between Go and the core |
| `link.go`, `link_system.go` | Linking the core |
| `dtl.h`, `lib/`, `conformance/` | Copies from the core, made by `update.sh` |

`conformance_test.go` runs the transforms that every implementation of DTL must pass,
with the input copied and with it left in place.
