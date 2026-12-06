package index

import (
	"fmt"
	"slices"
	"testing"
)

// keys collects every key in iteration order.
func keys[V any](ix *Index[V]) []string {
	var out []string
	ix.Each(func(k string, _ V) bool {
		out = append(out, k)
		return true
	})
	return out
}

func TestSetGet(t *testing.T) {
	ix := New[string]()
	ix.Set("b", "2")
	ix.Set("a", "1")
	ix.Set("c", "3")

	for k, want := range map[string]string{"a": "1", "b": "2", "c": "3"} {
		got, ok := ix.Get(k)
		if !ok || got != want {
			t.Errorf("Get(%q) = %q, %v; want %q, true", k, got, ok, want)
		}
	}
	if _, ok := ix.Get("missing"); ok {
		t.Error("Get(missing) found a value")
	}
	if ix.Len() != 3 {
		t.Errorf("Len() = %d, want 3", ix.Len())
	}
}

func TestLastWriteWins(t *testing.T) {
	ix := New[int]()
	ix.Set("k", 1)
	ix.Set("k", 2)
	ix.Set("k", 3)
	if got, _ := ix.Get("k"); got != 3 {
		t.Errorf("Get(k) = %d, want 3", got)
	}
	if ix.Len() != 1 {
		t.Errorf("Len() = %d, want 1", ix.Len())
	}
}

func TestKeysStaySorted(t *testing.T) {
	ix := New[int]()
	for _, k := range []string{"m", "c", "x", "a", "q", "b"} {
		ix.Set(k, 0)
	}
	got := keys(ix)
	if !slices.IsSorted(got) {
		t.Errorf("keys not sorted: %v", got)
	}
}

func TestDelete(t *testing.T) {
	ix := New[int]()
	ix.Set("a", 1)
	ix.Set("b", 2)
	ix.Set("c", 3)

	if !ix.Delete("b") {
		t.Error("Delete(b) = false, want true")
	}
	if ix.Delete("b") {
		t.Error("second Delete(b) = true, want false")
	}
	if got := keys(ix); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("keys after delete = %v", got)
	}
}

func TestRange(t *testing.T) {
	ix := New[int]()
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		ix.Set(k, 0)
	}

	tests := []struct {
		start, end string
		want       []string
	}{
		{"b", "d", []string{"b", "c", "d"}},
		{"", "c", []string{"a", "b", "c"}},
		{"d", "", []string{"d", "e"}},
		{"", "", []string{"a", "b", "c", "d", "e"}},
		{"bb", "cc", []string{"c"}},
		{"x", "z", nil},
		{"d", "b", nil},
	}
	for _, tt := range tests {
		var got []string
		ix.Range(tt.start, tt.end, func(k string, _ int) bool {
			got = append(got, k)
			return true
		})
		if !slices.Equal(got, tt.want) {
			t.Errorf("Range(%q, %q) = %v, want %v", tt.start, tt.end, got, tt.want)
		}
	}
}

func TestRangeStopsEarly(t *testing.T) {
	ix := New[int]()
	for i := range 10 {
		ix.Set(fmt.Sprint(i), i)
	}
	n := 0
	ix.Each(func(string, int) bool {
		n++
		return n < 3
	})
	if n != 3 {
		t.Errorf("visited %d entries, want 3", n)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	ix := New[[]string]()
	ix.Set("list", []string{"x"})

	cp := ix.Clone(func(v []string) []string { return slices.Clone(v) })
	cp.Set("other", nil)
	v, _ := cp.Get("list")
	v[0] = "changed"

	if ix.Len() != 1 {
		t.Errorf("original Len() = %d, want 1", ix.Len())
	}
	if orig, _ := ix.Get("list"); orig[0] != "x" {
		t.Errorf("original value changed to %q", orig[0])
	}
}

func TestClear(t *testing.T) {
	ix := New[int]()
	ix.Set("a", 1)
	ix.Clear()
	if ix.Len() != 0 {
		t.Errorf("Len() after Clear = %d", ix.Len())
	}
	if _, ok := ix.Get("a"); ok {
		t.Error("key still present after Clear")
	}
}
