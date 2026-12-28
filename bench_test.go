package dtl

import (
	"encoding/json"
	"fmt"
	"testing"
)

func rows(count int) []any {
	list := make([]any, count)
	for i := range list {
		list[i] = map[string]any{"id": i, "name": fmt.Sprint("User ", i), "price": float64(i) / 4, "ok": true}
	}
	return list
}

func benchmark(b *testing.B, input any, source string) {
	engine := newEngine(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := engine.Apply(background, input, source); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSmall(b *testing.B) {
	benchmark(b, map[string]any{"price": 2.5, "quantity": 4}, "(: $price * $quantity :)")
}

const lastRow = "(: $.[-1].name :)"
const everyRow = "(: length(grep($. '(: $item.price > 1000 :)')) :)"

func BenchmarkLastOf100000Copied(b *testing.B)    { benchmark(b, rows(100_000), lastRow) }
func BenchmarkLastOf100000InPlace(b *testing.B)   { benchmark(b, HostControl(rows(100_000)), lastRow) }
func BenchmarkFilterOf100000Copied(b *testing.B)  { benchmark(b, rows(100_000), everyRow) }
func BenchmarkFilterOf100000InPlace(b *testing.B) { benchmark(b, HostControl(rows(100_000)), everyRow) }
func BenchmarkResultOf100000AsGo(b *testing.B)    { benchmark(b, rows(100_000), "(: $. :)") }

func BenchmarkFilterOf100000AsJSON(b *testing.B) {
	text, _ := json.Marshal(rows(100_000))
	benchmark(b, json.RawMessage(text), everyRow)
}

func BenchmarkFilterOf100000AsValue(b *testing.B) {
	value, _ := NewValue(rows(100_000))
	benchmark(b, value, everyRow)
}
