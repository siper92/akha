package nav_test

import (
	"errors"
	"net/url"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
	"github.com/siper92/akha/projects/flow_gen/internal/view/nav"
)

func navKeyString(k versionkey.Key) string {
	if k == nil {
		return ""
	}

	return k.String()
}

func TestParse(t *testing.T) {
	q := url.Values{
		"run": {"run_a"},
		"key": {"v[2],step[plan],kind[def]"},
		"f":   {"status[done]"},
		"q":   {"hello"},
	}

	p, err := nav.Parse(q)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if p.Run != "run_a" || p.Query != "hello" {
		t.Fatalf("params = %+v", p)
	}
	if navKeyString(p.Key) != "kind[def],step[plan],v[2]" {
		t.Fatalf("key = %q", navKeyString(p.Key))
	}
	if navKeyString(p.Filter) != "status[done]" {
		t.Fatalf("filter = %q", navKeyString(p.Filter))
	}
}

func TestParseEmpty(t *testing.T) {
	p, err := nav.Parse(url.Values{})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if p.Run != "" || p.Query != "" || navKeyString(p.Key) != "" || navKeyString(p.Filter) != "" {
		t.Fatalf("empty params = %+v", p)
	}
	if p.URL("/") != "/" {
		t.Fatalf("URL of empty params = %q", p.URL("/"))
	}
}

func TestParseInvalid(t *testing.T) {
	cases := []url.Values{
		{"key": {"step[plan"}},
		{"key": {"Step[plan]"}},
		{"f": {"status"}},
	}

	for _, q := range cases {
		if _, err := nav.Parse(q); !errors.Is(err, versionkey.ErrInvalidKey) {
			t.Fatalf("Parse(%v) err = %v, want ErrInvalidKey", q, err)
		}
	}
}

func TestValuesRoundTrip(t *testing.T) {
	cases := []url.Values{
		{"run": {"run_a"}, "key": {"kind[def],step[plan],v[2]"}},
		{"key": {"note[a\\,b\\]c],tag[x],tag[y]"}},
		{"f": {"status[done]"}, "q": {"search text"}},
		{"key": {"doc[tree]"}},
	}

	for _, q := range cases {
		p, err := nav.Parse(q)
		if err != nil {
			t.Fatalf("Parse(%v): %v", q, err)
		}

		back, err := nav.Parse(p.Values())
		if err != nil {
			t.Fatalf("Parse(Values()): %v", err)
		}

		if back.Run != p.Run || back.Query != p.Query || navKeyString(back.Key) != navKeyString(p.Key) || navKeyString(back.Filter) != navKeyString(p.Filter) {
			t.Fatalf("round trip %+v -> %+v", p, back)
		}

		parsedURL, err := url.Parse(p.URL("/"))
		if err != nil {
			t.Fatalf("url.Parse: %v", err)
		}

		fromURL, err := nav.Parse(parsedURL.Query())
		if err != nil {
			t.Fatalf("Parse(URL query): %v", err)
		}

		if navKeyString(fromURL.Key) != navKeyString(p.Key) || fromURL.Run != p.Run || fromURL.Query != p.Query {
			t.Fatalf("URL round trip %+v -> %+v", p, fromURL)
		}
	}
}

func TestValuesOmitsEmpty(t *testing.T) {
	p := nav.Params{Run: "run_a"}
	v := p.Values()

	if v.Get("run") != "run_a" {
		t.Fatalf("run = %q", v.Get("run"))
	}
	for _, name := range []string{"key", "f", "q"} {
		if v.Has(name) {
			t.Fatalf("empty %s present in %v", name, v)
		}
	}
}

func TestWithWithout(t *testing.T) {
	p := nav.Params{Run: "run_a"}

	p = p.With(versionkey.KeyStep, "plan").With(versionkey.KeyKind, "def")
	if navKeyString(p.Key) != "kind[def],step[plan]" || p.Run != "run_a" {
		t.Fatalf("With = %+v / %q", p, navKeyString(p.Key))
	}

	replaced := p.With(versionkey.KeyKind, "output")
	if v, _ := versionkey.Get(replaced.Key, versionkey.KeyKind); v != "output" {
		t.Fatalf("With replace = %q", navKeyString(replaced.Key))
	}
	if navKeyString(p.Key) != "kind[def],step[plan]" {
		t.Fatalf("With mutated the receiver: %q", navKeyString(p.Key))
	}

	withVersion := p.With(versionkey.KeyVersion, "3")
	if navKeyString(withVersion.Key) != "kind[def],step[plan],v[3]" {
		t.Fatalf("With version = %q", navKeyString(withVersion.Key))
	}

	without := withVersion.Without(versionkey.KeyVersion)
	if navKeyString(without.Key) != "kind[def],step[plan]" {
		t.Fatalf("Without = %q", navKeyString(without.Key))
	}
	if navKeyString(withVersion.Key) != "kind[def],step[plan],v[3]" {
		t.Fatalf("Without mutated the receiver: %q", navKeyString(withVersion.Key))
	}

	if got := without.Without("missing"); navKeyString(got.Key) != navKeyString(without.Key) {
		t.Fatalf("Without(missing) = %q", navKeyString(got.Key))
	}

	empty := nav.Params{}.Without(versionkey.KeyStep)
	if navKeyString(empty.Key) != "" {
		t.Fatalf("Without on empty key = %q", navKeyString(empty.Key))
	}

	escaped := nav.Params{}.With("note", "a,b")
	back, err := nav.Parse(escaped.Values())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if v, _ := versionkey.Get(back.Key, "note"); v != "a,b" {
		t.Fatalf("escaped value round trip = %q", v)
	}
}

func TestURL(t *testing.T) {
	p := nav.Params{Run: "run_a"}.With(versionkey.KeyStep, "plan")

	u, err := url.Parse(p.URL("/edit"))
	if err != nil {
		t.Fatalf("url.Parse: %v", err)
	}

	if u.Path != "/edit" {
		t.Fatalf("path = %q", u.Path)
	}
	if u.Query().Get("run") != "run_a" || u.Query().Get("key") != "step[plan]" {
		t.Fatalf("query = %v", u.Query())
	}
}
