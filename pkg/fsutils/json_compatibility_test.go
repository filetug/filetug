package fsutils

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var errJSONFixture = errors.New("fixture JSON failure")

type jsonFixtureCustom string

func (v *jsonFixtureCustom) MarshalJSON() ([]byte, error) {
	if *v == "fail" {
		return nil, errJSONFixture
	}
	return []byte(`{"z":"<>&","a":null}`), nil
}
func (v *jsonFixtureCustom) UnmarshalJSON(data []byte) error {
	*v = jsonFixtureCustom(string(data))
	if string(data) == `"fail"` {
		return errJSONFixture
	}
	return nil
}

func TestLegacyJSONFileBytes(t *testing.T) {
	t.Parallel()
	custom := jsonFixtureCustom("ok")
	failure := jsonFixtureCustom("fail")
	values := map[string]any{
		"nil": nil, "nil map": map[string]any(nil), "empty map": map[string]any{},
		"nil pointer": (*jsonFixtureCustom)(nil), "custom": &custom, "custom error": &failure,
		"nonaddressable custom": map[string]any{"value": custom},
		"special values":        map[string]any{"z": []any{json.Number("9007199254740993"), uint64(math.MaxUint64), math.Copysign(0, -1)}, "a": "<>&\u2028\u2029雪\xff", "raw": json.RawMessage(`{"b":1e01,"a":"\u0061"}`)},
		"zero fields": struct {
			Zero  int      `json:"zero,omitempty"`
			Flag  bool     `json:"flag,omitempty"`
			Nil   []any    `json:"nil"`
			Empty []string `json:"empty"`
		}{Empty: []string{}},
		"invalid raw": json.RawMessage(`{`), "NaN": math.NaN(), "unsupported": make(chan int),
	}
	for name, value := range values {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var want bytes.Buffer
			encoder := json.NewEncoder(&want)
			encoder.SetIndent("", "\t")
			wantErr := encoder.Encode(value)
			path := filepath.Join(t.TempDir(), "data.json")
			if err := os.WriteFile(path, []byte("old data must be truncated even on marshal failure"), 0600); err != nil {
				t.Fatal(err)
			}
			gotErr := WriteJSONFile(path, value)
			if reflect.TypeOf(gotErr) != reflect.TypeOf(wantErr) || (gotErr != nil && gotErr.Error() != wantErr.Error()) || errors.Is(gotErr, errJSONFixture) != errors.Is(wantErr, errJSONFixture) {
				t.Fatalf("error changed: %T:%v want %T:%v", gotErr, gotErr, wantErr, wantErr)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want.Bytes()) || sha256.Sum256(got) != sha256.Sum256(want.Bytes()) {
				t.Fatalf("bytes/hash changed: %q want %q", got, want.Bytes())
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != 0600 {
				t.Fatalf("existing permissions changed: %v", info.Mode())
			}
		})
	}
}

func TestLegacyJSONFileRead(t *testing.T) {
	t.Parallel()
	sources := []string{``, " \n\t", `null`, `1true`, `1x`, `truefalse`, `{}x`, `[1]garbage`, `"x"foo`, `1 2`, `1e1000`, `9007199254740993`, `-0.00`,
		`{"Name":"first","name":"last","N":2,"Values":null,"Metadata":{"x":9007199254740993},"Raw":{"a":1e01}}`,
		`{"NAME":"<>&\u2028雪","N":1,"n":null,"Values":[],"Metadata":{}}`,
		"{\"Name\":\"\xff\",\"N\":3}", `{"Name":"\ud800"}`, `{"N":"bad","Name":"after"}`, `  {"N":1.5}`, `{"N":18446744073709551616}`,
		`"fail"`, `"custom"`, `{"a":{} ,`, `{"a":`, `{"a"`, `{"a" tru`, `{"a":tru`, `{"a":1,}`, `[1,]`, `{"a":"\v"}`, `01`,
	}
	complete := `{"Name":"example","N":17,"Metadata":{"x":[1,null]}}`
	for i := 0; i < len(complete); i++ {
		sources = append(sources, complete[:i])
	}
	factories := map[string]func() any{
		"nil target":       func() any { return nil },
		"typed nil target": func() any { var target *int; return target },
		"generic":          func() any { var v any = map[string]any{"old": true}; return &v },
		"typed": func() any {
			return &struct {
				Name     string
				N        int
				Values   []string
				Metadata map[string]any
				Raw      json.RawMessage
			}{Name: "before", N: 7, Values: []string{"old"}, Metadata: map[string]any{"old": true}}
		},
		"custom": func() any { v := jsonFixtureCustom("before"); return &v },
	}
	for kind, newTarget := range factories {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			for _, source := range sources {
				want, got := newTarget(), newTarget()
				wantErr := json.NewDecoder(strings.NewReader(source)).Decode(want)
				path := filepath.Join(t.TempDir(), "input.json")
				if err := os.WriteFile(path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
				gotErr := ReadJSONFile(path, true, got)
				if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(gotErr, wantErr) {
					t.Fatalf("%q changed: got %#v %T:%v want %#v %T:%v", source, got, gotErr, gotErr, want, wantErr, wantErr)
				}
			}
		})
	}
}
