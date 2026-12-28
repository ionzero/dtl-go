package dtl

import (
	"encoding/json"
	"errors"
	"testing"
)

// table is a million rows that are never built: {"rows": [{"id": 0}, ...]}.
type table struct {
	reads  int
	failAt int
}

func (table *table) Read(path []any) (any, error) {
	table.reads++
	switch {
	case table.reads == table.failAt:
		return nil, errDatabase
	case len(path) == 0:
		return ObjectInHost(), nil
	case len(path) == 1 && path[0] == "rows":
		return ArrayInHost(1_000_000), nil
	case len(path) == 2 && path[0] == "rows":
		return map[string]any{"id": path[1]}, nil
	}
	return Undefined, nil
}

func (table *table) Keys(path []any) ([]string, error) {
	if table.failAt < 0 {
		return nil, errDatabase
	}
	return []string{"rows"}, nil
}

func TestAHostIsOnlyAskedForWhatIsUsed(t *testing.T) {
	engine := newEngine(t)
	for _, test := range []struct {
		source   string
		expected any
		reads    int
	}{
		{"length($rows)", json.Number("1000000"), 2},
		{"$rows[-1].id + $rows[-1].id", json.Number("1999998"), 3},
		{"first($rows '(: $item.id > 2 :)')", map[string]any{"id": json.Number("3")}, 6},
		{"keys($.)", []any{"rows"}, 1},
		{"$nothing", Undefined, 2},
	} {
		host := &table{}
		gives(t, engine, host, test.source, test.expected)
		if host.reads != test.reads {
			t.Errorf("%s takes %d reads, not %d", test.source, host.reads, test.reads)
		}
	}
	for source, failAt := range map[string]int{"$rows.5.id || 'none'": 3, "keys($.)": -1} {
		err := fails(t, engine, &table{failAt: failAt}, source, ErrHost)
		if !errors.Is(err, errDatabase) {
			t.Error(err)
		}
	}
}

type person struct {
	Name string `json:"name"`
	Tags []string
}

func TestHostControlReadsGoDataInPlace(t *testing.T) {
	engine := newEngine(t)
	people := []*person{{"Ann", []string{"x", "y"}}, {"Bob", nil}}
	inner := map[string]any{"people": &people, "n": 1}
	data := map[string]any{"in": &inner, "none": nil, "big": make([]int, 100)}
	for source, expected := range map[string]any{
		"$in.people.0.name":         "Ann",
		"length($in.people.0.Tags)": json.Number("2"),
		"$in.people.9.name":         Undefined,
		"$in.people.name":           Undefined,
		"$in.n.more":                Undefined,
		"$big.99 + $big[-1]":        json.Number("0"),
		"length($big)":              json.Number("100"),
		"typeof($none)":             "undefined",
		"join(keys($.) ',')":        "big,in,none",
		"join(map($in.people '(: $item.name :)') ' & ')": "Ann & Bob",
	} {
		gives(t, engine, HostControl(data), source, expected)
		gives(t, engine, data, source, expected)
	}
}
