package versionkey_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
)

func TestParseData(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want map[string]string
	}{
		{"empty", "", map[string]string{}},
		{"single", "step[plan]", map[string]string{"step": "plan"}},
		{"many", "step[plan],kind[def],v[2]", map[string]string{"step": "plan", "kind": "def", "v": "2"}},
		{"empty value", "note[]", map[string]string{"note": ""}},
		{"repeated key", "tag[a],tag[b]", map[string]string{"tag": "a|b"}},
		{"repeated key keeps order", "tag[b],tag[a]", map[string]string{"tag": "b|a"}},
		{"repeated key mixed", "tag[a],step[plan],tag[b]", map[string]string{"tag": "a|b", "step": "plan"}},
		{"escaped chars", `note[a\,b\]c\[d\\e]`, map[string]string{"note": `a,b]c[d\\e`}},
		{"pipe in string form", "note[a|b]", map[string]string{"note": `a\|b`}},
		{"key chars", "a.b_c-d9[x]", map[string]string{"a.b_c-d9": "x"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := versionkey.ParseData(tc.in)
			if err != nil {
				t.Fatalf("ParseData(%q): %v", tc.in, err)
			}

			if !maps.Equal(got, tc.want) {
				t.Fatalf("ParseData(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseInvalid(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"upper case key", "Step[plan]"},
		{"digit first", "1a[x]"},
		{"bad char in key", "st ep[x]"},
		{"empty key", "[x]"},
		{"unbalanced", "step[plan"},
		{"unbalanced second", "step[plan],kind[def"},
		{"dangling escape", `step[plan\`},
		{"entry without bracket", "step"},
		{"entry without bracket after comma", "step[plan],kind"},
		{"missing comma", "step[plan]kind[def]"},
		{"unescaped open bracket", "step[a[b]]"},
		{"trailing comma", "step[plan],"},
		{"leading comma", ",step[plan]"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := versionkey.Parse(tc.in)
			if !errors.Is(err, versionkey.ErrInvalidKey) {
				t.Fatalf("Parse(%q) err = %v, want ErrInvalidKey", tc.in, err)
			}

			_, err = versionkey.ParseData(tc.in)
			if !errors.Is(err, versionkey.ErrInvalidKey) {
				t.Fatalf("ParseData(%q) err = %v, want ErrInvalidKey", tc.in, err)
			}

			_, err = versionkey.SVersionKey(tc.in).Key()
			if !errors.Is(err, versionkey.ErrInvalidKey) {
				t.Fatalf("SVersionKey(%q).Key() err = %v, want ErrInvalidKey", tc.in, err)
			}
		})
	}
}

func TestFormat(t *testing.T) {
	cases := []struct {
		name string
		in   map[string]string
		want string
	}{
		{"empty", map[string]string{}, ""},
		{"nil", nil, ""},
		{"sorted", map[string]string{"v": "2", "step": "plan", "kind": "def"}, "kind[def],step[plan],v[2]"},
		{"repeated", map[string]string{"tag": "a|b"}, "tag[a],tag[b]"},
		{"repeated keeps split order", map[string]string{"tag": "b|a", "step": "x"}, "step[x],tag[b],tag[a]"},
		{"escapes", map[string]string{"note": `a,b]c[d\\e`}, `note[a\,b\]c\[d\\e]`},
		{"escaped pipe", map[string]string{"note": `a\|b`}, "note[a|b]"},
		{"empty value", map[string]string{"note": ""}, "note[]"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := versionkey.Format(tc.in)
			if err != nil {
				t.Fatalf("Format: %v", err)
			}

			if got != tc.want {
				t.Fatalf("Format(%v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestFormatInvalidName(t *testing.T) {
	for _, name := range []string{"Bad", "1x", "", "a b", "a[b"} {
		_, err := versionkey.Format(map[string]string{name: "x"})
		if !errors.Is(err, versionkey.ErrInvalidKey) {
			t.Fatalf("Format(%q) err = %v, want ErrInvalidKey", name, err)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	cases := []map[string]string{
		{},
		{"step": "plan"},
		{"step": "plan", "kind": "def", "v": "2"},
		{"tag": "a|b|c"},
		{"note": `x,y]z[w\\q`},
		{"note": `a\|b`, "tag": "a|b"},
		{"empty": ""},
	}

	for _, data := range cases {
		s, err := versionkey.Format(data)
		if err != nil {
			t.Fatalf("Format(%v): %v", data, err)
		}

		k, err := versionkey.Parse(s)
		if err != nil {
			t.Fatalf("Parse(%q): %v", s, err)
		}

		if !maps.Equal(k.GetData(), data) {
			t.Fatalf("round trip %v -> %q -> %v", data, s, k.GetData())
		}

		if k.String() != s {
			t.Fatalf("String() = %q, want %q", k.String(), s)
		}
	}
}

func TestCanonicalString(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"v[2],step[plan],kind[def]", "kind[def],step[plan],v[2]"},
		{"tag[a],step[x],tag[b]", "step[x],tag[a],tag[b]"},
		{"", ""},
	}

	for _, tc := range cases {
		k, err := versionkey.Parse(tc.in)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tc.in, err)
		}

		if k.String() != tc.want {
			t.Fatalf("Parse(%q).String() = %q, want %q", tc.in, k.String(), tc.want)
		}
	}
}

func TestJoinSplit(t *testing.T) {
	cases := []struct {
		name   string
		values []string
		joined string
	}{
		{"single", []string{"a"}, "a"},
		{"two", []string{"a", "b"}, "a|b"},
		{"pipe escaped", []string{"a|b", "c"}, `a\|b|c`},
		{"backslash escaped", []string{`c\d`}, `c\\d`},
		{"empty value", []string{""}, ""},
		{"empty middle", []string{"a", "", "b"}, "a||b"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := versionkey.Join(tc.values...)
			if got != tc.joined {
				t.Fatalf("Join(%q) = %q, want %q", tc.values, got, tc.joined)
			}

			back := versionkey.Split(got)
			if !slices.Equal(back, tc.values) {
				t.Fatalf("Split(%q) = %q, want %q", got, back, tc.values)
			}
		})
	}
}

func TestSplitEmpty(t *testing.T) {
	got := versionkey.Split("")
	if !slices.Equal(got, []string{""}) {
		t.Fatalf("Split(\"\") = %q, want [\"\"]", got)
	}
}

func TestNew(t *testing.T) {
	data := map[string]string{"step": "plan"}
	k, err := versionkey.New(data)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	data["step"] = "changed"
	if v, _ := versionkey.Get(k, "step"); v != "plan" {
		t.Fatalf("New must copy input, got %q", v)
	}

	got := k.GetData()
	got["step"] = "mutated"
	if v, _ := versionkey.Get(k, "step"); v != "plan" {
		t.Fatalf("GetData must return a copy, got %q", v)
	}

	if _, err := versionkey.New(map[string]string{"Bad": "x"}); !errors.Is(err, versionkey.ErrInvalidKey) {
		t.Fatalf("New invalid name err = %v, want ErrInvalidKey", err)
	}

	empty, err := versionkey.New(nil)
	if err != nil {
		t.Fatalf("New(nil): %v", err)
	}
	if empty.String() != "" || len(empty.GetData()) != 0 {
		t.Fatalf("New(nil) = %q", empty.String())
	}
}

func TestGetSetMerge(t *testing.T) {
	if v, ok := versionkey.Get(nil, "step"); ok || v != "" {
		t.Fatalf("Get(nil) = %q, %v", v, ok)
	}

	k, err := versionkey.Set(nil, versionkey.KeyStep, "plan")
	if err != nil {
		t.Fatalf("Set(nil): %v", err)
	}
	if k.String() != "step[plan]" {
		t.Fatalf("Set(nil) = %q", k.String())
	}

	k2, err := versionkey.Set(k, versionkey.KeyVersion, "3")
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	if k2.String() != "step[plan],v[3]" {
		t.Fatalf("Set = %q", k2.String())
	}
	if k.String() != "step[plan]" {
		t.Fatalf("Set must not mutate input, got %q", k.String())
	}

	k3, err := versionkey.Set(k2, versionkey.KeyVersion, "4")
	if err != nil {
		t.Fatalf("Set replace: %v", err)
	}
	if v, _ := versionkey.Get(k3, versionkey.KeyVersion); v != "4" {
		t.Fatalf("Set replace = %q", v)
	}

	if _, err := versionkey.Set(k, "Bad", "x"); !errors.Is(err, versionkey.ErrInvalidKey) {
		t.Fatalf("Set invalid err = %v", err)
	}

	if m := versionkey.Merge(nil, nil); m == nil || m.String() != "" {
		t.Fatalf("Merge(nil, nil) = %v", m)
	}

	base, _ := versionkey.Parse("kind[def],step[plan],v[1]")
	over, _ := versionkey.Parse("v[2],by[view]")
	merged := versionkey.Merge(base, over)
	if merged.String() != "by[view],kind[def],step[plan],v[2]" {
		t.Fatalf("Merge = %q", merged.String())
	}
	if base.String() != "kind[def],step[plan],v[1]" {
		t.Fatalf("Merge must not mutate base, got %q", base.String())
	}

	if versionkey.Merge(base, nil).String() != base.String() {
		t.Fatalf("Merge(base, nil) changed the key")
	}
	if versionkey.Merge(nil, over).String() != over.String() {
		t.Fatalf("Merge(nil, over) changed the key")
	}
}

func TestStandardNames(t *testing.T) {
	cases := map[string]string{
		versionkey.KeyStep:    "step",
		versionkey.KeyKind:    "kind",
		versionkey.KeyVersion: "v",
		versionkey.KeyFlow:    "flow",
		versionkey.KeyStory:   "story",
		versionkey.KeyTask:    "task",
		versionkey.KeySection: "sec",
		versionkey.KeyModel:   "model",
		versionkey.KeyPath:    "path",
		versionkey.KeyBy:      "by",
		versionkey.KeyFrom:    "from",
		versionkey.KeyStatus:  "status",
		versionkey.KeyTag:     "tag",
	}

	for got, want := range cases {
		if got != want {
			t.Fatalf("constant = %q, want %q", got, want)
		}

		if _, err := versionkey.New(map[string]string{got: "x"}); err != nil {
			t.Fatalf("standard name %q rejected: %v", got, err)
		}
	}
}
