package dtl

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// A recorded transform. In its data, {"$t": ...} marks what JSON cannot hold.
type recorded struct {
	Input, Transforms any
	Result            *any
	Name              string
	Tetchy            bool
}

type change struct {
	Expression, Now any
}

func readJSON(t *testing.T, text []byte, target any) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		t.Fatal(err)
	}
}

func fromRecord(data any) any {
	switch data := data.(type) {
	case []any:
		for i, item := range data {
			data[i] = fromRecord(item)
		}
	case map[string]any:
		switch data["$t"] {
		case "undef", "num":
			return Undefined
		case "big":
			return json.Number(data["v"].(string))
		case "bytes":
			var numbers []byte
			for _, item := range data["v"].([]any) {
				number, _ := item.(json.Number).Int64()
				numbers = append(numbers, byte(number))
			}
			return numbers
		case "regex":
			parts := data["v"].([]any)
			return "/" + parts[0].(string) + "/" + parts[1].(string)
		}
		for key, field := range data {
			data[key] = fromRecord(field)
		}
	}
	return data
}

// agree compares results as the test of the core does: numbers as float64, and
// an undefined field is the same as none.
func agree(ours, theirs any) bool {
	switch ours := ours.(type) {
	case json.Number:
		theirs, ok := theirs.(json.Number)
		a, _ := ours.Float64()
		b, _ := theirs.Float64()
		return ok && a == b
	case []any:
		theirs, ok := theirs.([]any)
		if !ok || len(ours) != len(theirs) {
			return false
		}
		for i := range ours {
			if !agree(ours[i], theirs[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		theirs, ok := theirs.(map[string]any)
		return ok && covers(ours, theirs) && covers(theirs, ours)
	case nil, undefined:
		return theirs == nil || theirs == any(Undefined)
	}
	return reflect.DeepEqual(ours, theirs)
}

func covers(a, b map[string]any) bool {
	for key, field := range a {
		other, found := b[key]
		if !found {
			other = Undefined
		}
		if !agree(field, other) {
			return false
		}
	}
	return true
}

func inAnyOrder(result any) string {
	list, _ := result.([]any)
	texts := make([]string, len(list))
	for i, item := range list {
		text, _ := json.Marshal(item)
		texts[i] = string(text)
	}
	sort.Strings(texts)
	return strings.Join(texts, "\n")
}

// The transforms recorded from DTL 6.0 give the same here as in the core, with
// the input copied and with it left in place.
func TestRecordedTransforms(t *testing.T) {
	text, err := os.ReadFile("conformance/cases.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	list, _ := os.ReadFile("conformance/changed.json")
	var changes []change
	readJSON(t, list, &changes)
	engine := newEngine(t, WithTimezone("America/Denver"))
	count, wrong, reordered := 0, 0, 0
	for _, line := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		var test recorded
		readJSON(t, []byte(line), &test)
		expected, expression := test.Result, test.Transforms
		if named, ok := expression.(map[string]any); ok && named["out"] != nil {
			expression = named["out"]
		}
		varies := false
		for _, change := range changes {
			if reflect.DeepEqual(change.Expression, expression) {
				varies = change.Now == "varies"
				if expected = &change.Now; change.Now == "error" {
					expected = nil
				}
			}
		}
		if expected != nil {
			result := fromRecord(*expected)
			expected = &result
		}
		input, transforms := fromRecord(test.Input), fromRecord(test.Transforms)
		for _, input := range []any{input, HostControl(input)} {
			result, err := engine.Apply(background, input, transforms, WithName(test.Name), WithTetchy(test.Tetchy))
			count++
			if varies && err == nil || expected == nil && err != nil || expected != nil && err == nil && agree(result, *expected) {
				continue
			}
			if err == nil && expected != nil && inAnyOrder(result) == inAnyOrder(*expected) {
				reordered++ // Go's maps do not keep the order of keys.
				continue
			}
			if wrong++; wrong < 10 {
				t.Errorf("%.300s\ngives %v %v", line, result, err)
			}
		}
	}
	if count < 1900 || reordered != 4 {
		t.Error(count, "runs,", reordered, "in another order")
	}
}
