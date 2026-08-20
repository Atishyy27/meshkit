package v1beta1

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Create() builds a filter from a decoded map supplied by the caller, so the
// "name" key may be absent or hold a non-string. A bare `m["name"].(string)`
// panics in both cases: a missing key yields a nil interface, and a wrong type
// fails the assertion outright. ConnectionFilter already takes the comma-ok
// form; ModelFilter and ComponentFilter must behave the same way.
func TestFilterCreateIgnoresMissingOrMistypedName(t *testing.T) {
	cases := []struct {
		name string
		in   map[string]interface{}
	}{
		{"missing name", map[string]interface{}{"other": "x"}},
		{"nil name", map[string]interface{}{"name": nil}},
		{"non-string name", map[string]interface{}{"name": 123}},
		{"empty map", map[string]interface{}{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mf := &ModelFilter{}
			assert.NotPanics(t, func() { mf.Create(tc.in) })
			assert.Empty(t, mf.Name)

			cf := &ComponentFilter{}
			assert.NotPanics(t, func() { cf.Create(tc.in) })
			assert.Empty(t, cf.Name)
		})
	}
}

func TestFilterCreateKeepsStringName(t *testing.T) {
	m := map[string]interface{}{"name": "kubernetes"}

	mf := &ModelFilter{}
	mf.Create(m)
	assert.Equal(t, "kubernetes", mf.Name)

	cf := &ComponentFilter{}
	cf.Create(m)
	assert.Equal(t, "kubernetes", cf.Name)
}
