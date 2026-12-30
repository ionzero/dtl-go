# DTL for Go

[Website](https://getdtl.org) | [The language](https://github.com/ionzero/dtl) |
[Helpers](https://github.com/ionzero/dtl/blob/master/docs/helpers.md) |
[Bug reports](https://github.com/ionzero/dtl/issues) |
[Live help (Discord)](https://discord.gg/ECA4H3PuAE)

DTL, short for Data Transformation Language, turns data into other data. You describe the
output that you want, and DTL makes it from the input. It is ideal for structured data from
databases, APIs and files, whether you need simple JSON templating or intricate data
restructuring.

A transform looks like the output, with expressions between happy tags, `(:` and `:)`:

```json
{
    "out": {
        "name": "(: $first_name & ' ' & $last_name :)",
        "total": "(: $price * $quantity :)",
        "large_items": "(: grep($items '(: $item.price > 100 :)') :)"
    }
}
```

Transforms are data. You can keep them in a file or a database, and change them without a new
build of your program. The same transform gives the same result in each language that has a
DTL package. [Learn DTL in ten minutes](https://github.com/ionzero/dtl#learn-dtl-in-ten-minutes)
shows you the language.

## Use DTL

```sh
go get ionzero.com/dtl/v7
```

```go
package main

import (
	"context"
	"fmt"
	"time"

	"ionzero.com/dtl/v7"
)

func main() {
	engine, err := dtl.New(dtl.WithTimeLimit(time.Second))
	if err != nil {
		panic(err)
	}
	order := map[string]any{"price": 2.5, "quantity": 4}
	total, err := engine.Apply(context.Background(), order, "(: $price * $quantity :)")
	fmt.Println(total, err) // 10 <nil>
}
```

Make one engine, and use it for all your transforms. An engine keeps the expressions that it
knows. Many goroutines can use it at the same time.

This package uses cgo. Thus you must have:

- Go 1.24 or later
- A C compiler
- Linux on x86-64, with glibc 2.34 or later

The DTL library is in this package, and becomes a part of your program. For a different
platform, install [libdtl](https://github.com/ionzero/dtl/blob/master/crates/dtl-c/README.md)
and use the build tag `dtl_system`. Windows is not available.

## The functions

| Function | Result |
| --- | --- |
| `engine.Apply(ctx, input, transform, options...)` | The output, as Go data |
| `engine.ApplyTo(ctx, &target, input, transform, options...)` | The output, in your own type |
| `engine.Validate(transform)` | The errors in a transform. DTL does not run it |
| `engine.Register(name, kind, helper)` | An error if the helper is not correct |
| `dtl.NewValue(data)` | Data that DTL can use many times and converts only once |
| `dtl.HostControl(data)` | Input that stays in Go. DTL copies only the parts that it uses |

Give options to `dtl.New()` for all runs, or to `Apply()` for one run. For example,
`WithTimezone()` sets the time zone, and `WithName()` selects the transform to start with.
[The settings](https://github.com/ionzero/dtl/blob/master/docs/running-transforms.md#settings)
are the same in all languages. `go doc -all ionzero.com/dtl/v7` shows the full documentation.

**If you do not know who wrote a transform, use `WithTimeLimit()`.**

## Add your own helpers

A helper is a function that expressions can use. `Register()` adds a helper for one type of
first argument. `dtl.KindAny` is for all types:

```go
prices := map[string]float64{"tea": 3, "coffee": 4}

err = engine.Register("price_of", dtl.KindText, func(call *dtl.Call, args []any) (any, error) {
	if price, ok := prices[args[0].(string)]; ok {
		return price, nil
	}
	return dtl.Undefined, nil
})

// (: price_of($item) * $quantity :)
```

Register all helpers before you use the engine for the first time.

## Know your data

- **Data that is not there** gives `dtl.Undefined`. It is not an error.
- **Errors:** Use `errors.Is()` to find the cause of an error, for example
  `errors.Is(err, dtl.ErrParse)`.
- **Numbers** are exact in DTL. A result is a `json.Number`. `ApplyTo()` puts results in your
  own types.
- **Object keys:** A Go map has no sequence, so DTL gets the keys in alphabetical order. If the
  sequence is important, use a `json.RawMessage`.
- **Warnings:** Issues that the dtl-core identifies with transforms provided.
  `WithWarn()` tells your program which expressions to change.
- **Stop a run:** A run stops when its context is done.
- **Panics:** If a helper panics, the panic goes through `Apply()` to your code.

## Speed

This table shows the time for 100,000 rows of four fields on a small server.

| Transform | A usual call | With `HostControl` | With `NewValue` |
| --- | --- | --- | --- |
| Get one field of the last row | 300 ms | 0.007 ms | |
| Examine one field of each row | 380 ms | 540 ms | 82 ms |

- Use `HostControl()` if the input is large and the transform uses only a small part of it.
- Use `NewValue()` if you use the same data or the same transforms many times.
- A small transform takes approximately 4 microseconds.

## Get help

If you want help, or if you have an idea, talk with us on the
[DTL Discord](https://discord.gg/ECA4H3PuAE). If you find a bug, please open an
[issue](https://github.com/ionzero/dtl/issues). If you want to change this package, read
[Development](docs/development.md).

## License

LGPL 2.1 or later. See [LICENSE](LICENSE).
