# Development

This page is for people who work on `dtl-go`. The language and the issues are in
[ionzero/dtl](https://github.com/ionzero/dtl). The
[rules for the code](https://github.com/ionzero/dtl/blob/master/docs/development.md#rules-for-the-code)
are also there.

## Build and test

`lib/`, `dtl.h` and `conformance/` are copies from the `dtl` repository. `update.sh` replaces
them. To test a change to the core:

1. Put the `dtl` repository in the same folder as this repository.
2. Build the C library. You must have Rust, Python and `cargo-c`:
   `../dtl/crates/dtl-c/package.sh /tmp/dtl`
3. Copy the library to this repository, and run the tests:
   `./update.sh ../dtl /tmp/dtl/*.tar.gz && go test`

## Release a version

1. Release `dtl` first.
2. Start *Update DTL* on the Actions page of this repository. It makes a pull request with the
   libraries for all platforms.
3. Merge the pull request.
4. Tag the commit with the same version as `dtl`, for example `v7.0.0`.

## The address of the package

Go gets the location of this repository from the pages `ionzero.com/dtl` and
`ionzero.com/dtl/v7`. The two pages must have this line in the `<head>`:

```html
<meta name="go-import" content="ionzero.com/dtl git https://github.com/ionzero/dtl-go">
```

## Files

| File | Function |
| --- | --- |
| `dtl.go`, `option.go`, `validate.go` | The engine, its options, and the check of transforms |
| `value.go`, `errors.go` | `Value`, `Undefined`, the types and the errors |
| `encode.go` | Changes Go data to DTL data |
| `decode.go` | Changes DTL data to Go data |
| `helper.go` | Helpers in Go |
| `host.go` | Input that stays in Go |
| `run.go` | One run: its options, how it stops, and panics |
| `callbacks.go` | The functions that the core calls during a run |
| `bridge.c`, `bridge.h` | The C code between Go and the core |
| `link.go`, `link_system.go` | Link the library |
| `dtl.h`, `lib/`, `conformance/` | Copies from the core |

`conformance_test.go` runs the transforms that all DTL packages must pass. It runs them with a
copy of the input, and with the input in Go.
