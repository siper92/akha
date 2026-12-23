package nav

import (
	"fmt"
	"net/url"

	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
)

type Params struct {
	Run    string
	Key    versionkey.Key
	Filter versionkey.Key
	Query  string
}

func Parse(q url.Values) (Params, error) {
	key, err := versionkey.Parse(q.Get("key"))
	if err != nil {
		return Params{}, fmt.Errorf("key: %w", err)
	}

	filter, err := versionkey.Parse(q.Get("f"))
	if err != nil {
		return Params{}, fmt.Errorf("filter: %w", err)
	}

	return Params{Run: q.Get("run"), Key: key, Filter: filter, Query: q.Get("q")}, nil
}

func keyString(k versionkey.Key) string {
	if k == nil {
		return ""
	}

	return k.String()
}

func dataOf(k versionkey.Key) map[string]string {
	if k == nil {
		return map[string]string{}
	}

	return k.GetData()
}

func (p Params) Values() url.Values {
	v := url.Values{}
	if p.Run != "" {
		v.Set("run", p.Run)
	}

	if s := keyString(p.Key); s != "" {
		v.Set("key", s)
	}

	if s := keyString(p.Filter); s != "" {
		v.Set("f", s)
	}

	if p.Query != "" {
		v.Set("q", p.Query)
	}

	return v
}

func (p Params) URL(path string) string {
	enc := p.Values().Encode()
	if enc == "" {
		return path
	}

	return path + "?" + enc
}

func (p Params) withKeyData(data map[string]string) Params {
	k, err := versionkey.New(data)
	if err != nil {
		return p
	}

	p.Key = k

	return p
}

func (p Params) With(name string, value string) Params {
	k, err := versionkey.Set(p.Key, name, value)
	if err != nil {
		return p
	}

	p.Key = k

	return p
}

func (p Params) Without(name string) Params {
	data := dataOf(p.Key)
	delete(data, name)

	return p.withKeyData(data)
}

func (p Params) Keep(names ...string) Params {
	data := dataOf(p.Key)
	kept := map[string]string{}
	for _, n := range names {
		if v, ok := data[n]; ok {
			kept[n] = v
		}
	}

	out := Params{Run: p.Run}

	return out.withKeyData(kept)
}

func (p Params) WithFilter(name string, value string) Params {
	k, err := versionkey.Set(p.Filter, name, value)
	if err != nil {
		return p
	}

	p.Filter = k

	return p
}

func (p Params) WithoutFilter(name string) Params {
	data := dataOf(p.Filter)
	delete(data, name)

	k, err := versionkey.New(data)
	if err != nil {
		return p
	}

	p.Filter = k

	return p
}
