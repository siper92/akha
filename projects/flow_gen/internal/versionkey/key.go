package versionkey

import "maps"

type Key interface {
	GetData() map[string]string
	String() string
}

type SVersionKey string

func (s SVersionKey) Key() (Key, error) {
	return Parse(string(s))
}

type key struct {
	data map[string]string
}

var _ Key = (*key)(nil)

func (k *key) GetData() map[string]string {
	if k == nil || k.data == nil {
		return map[string]string{}
	}

	return maps.Clone(k.data)
}

func (k *key) String() string {
	s, err := Format(k.GetData())
	if err != nil {
		return ""
	}

	return s
}

func New(data map[string]string) (Key, error) {
	for name := range data {
		if err := validName(name); err != nil {
			return nil, err
		}
	}

	cp := map[string]string{}
	maps.Copy(cp, data)

	return &key{data: cp}, nil
}

func dataOf(k Key) map[string]string {
	if k == nil {
		return map[string]string{}
	}

	return k.GetData()
}

func Get(k Key, name string) (string, bool) {
	v, ok := dataOf(k)[name]

	return v, ok
}

func Set(k Key, name string, value string) (Key, error) {
	if err := validName(name); err != nil {
		return nil, err
	}

	data := dataOf(k)
	data[name] = value

	return New(data)
}

func Merge(base Key, over Key) Key {
	data := dataOf(base)
	maps.Copy(data, dataOf(over))

	return &key{data: data}
}
