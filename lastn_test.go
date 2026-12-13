package lastn

import (
	"reflect"
	"sync"
	"testing"
)

func addRange(c *Cache[int], from, to int) {
	for i := from; i < to; i++ {
		c.Add(i)
	}
}

func TestEmpty(t *testing.T) {
	c := New[int](3)

	if got := c.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
	if got := c.Elements(); len(got) != 0 {
		t.Errorf("Elements() = %v, want empty", got)
	}
	if got := c.ElementsReversed(); len(got) != 0 {
		t.Errorf("ElementsReversed() = %v, want empty", got)
	}
}

func TestBelowCapacityKeepsEverything(t *testing.T) {
	c := New[int](10)
	addRange(c, 0, 5)

	if got := c.Len(); got != 5 {
		t.Errorf("Len() = %d, want 5", got)
	}
	if got, want := c.Elements(), []int{0, 1, 2, 3, 4}; !reflect.DeepEqual(got, want) {
		t.Errorf("Elements() = %v, want %v", got, want)
	}
}

func TestKeepsNewestInOrder(t *testing.T) {
	tests := []struct {
		name  string
		max   int
		added int
		want  []int
	}{
		{"exactly full", 5, 5, []int{0, 1, 2, 3, 4}},
		{"one over", 5, 6, []int{1, 2, 3, 4, 5}},
		{"double", 5, 10, []int{5, 6, 7, 8, 9}},
		{"wrapped several times", 3, 11, []int{8, 9, 10}},
		{"size one", 1, 4, []int{3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New[int](tt.max)
			addRange(c, 0, tt.added)

			if got := c.Len(); got != len(tt.want) {
				t.Errorf("Len() = %d, want %d", got, len(tt.want))
			}
			if got := c.Elements(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Elements() = %v, want %v", got, tt.want)
			}

			reversed := make([]int, len(tt.want))
			for i, v := range tt.want {
				reversed[len(tt.want)-1-i] = v
			}
			if got := c.ElementsReversed(); !reflect.DeepEqual(got, reversed) {
				t.Errorf("ElementsReversed() = %v, want %v", got, reversed)
			}
		})
	}
}

func TestReturnedSlicesAreCopies(t *testing.T) {
	c := New[int](3)
	addRange(c, 0, 3)

	elems := c.Elements()
	rev := c.ElementsReversed()
	addRange(c, 3, 5)
	elems[0] = 100

	if want := []int{100, 1, 2}; !reflect.DeepEqual(elems, want) {
		t.Errorf("earlier Elements() result changed to %v, want %v", elems, want)
	}
	if want := []int{2, 1, 0}; !reflect.DeepEqual(rev, want) {
		t.Errorf("earlier ElementsReversed() result changed to %v, want %v", rev, want)
	}
	if got, want := c.Elements(), []int{2, 3, 4}; !reflect.DeepEqual(got, want) {
		t.Errorf("Elements() = %v, want %v (cache changed through a returned slice?)", got, want)
	}
}

func TestStructElements(t *testing.T) {
	type download struct{ uid string }

	c := New[download](2)
	c.Add(download{"a"})
	c.Add(download{"b"})
	c.Add(download{"c"})

	if got, want := c.Elements(), []download{{"b"}, {"c"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Elements() = %v, want %v", got, want)
	}
}

func TestNewRejectsInvalidSize(t *testing.T) {
	for _, size := range []int{0, -1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("New(%d) did not panic", size)
				}
			}()
			New[int](size)
		}()
	}
}

func TestMaxElements(t *testing.T) {
	if got := New[int](7).MaxElements(); got != 7 {
		t.Errorf("MaxElements() = %d, want 7", got)
	}
}

// TestConcurrentUse is meant to run with -race.
func TestConcurrentUse(t *testing.T) {
	const maxN = 50
	c := New[int](maxN)

	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(2)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				c.Add(w*1000 + i)
			}
		}(w)
		go func() {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				if n := len(c.Elements()); n > maxN {
					t.Errorf("Elements() returned %d elements, max is %d", n, maxN)
					return
				}
				_ = c.ElementsReversed()
				_ = c.Len()
			}
		}()
	}
	wg.Wait()

	if got := c.Len(); got != maxN {
		t.Errorf("Len() = %d, want %d", got, maxN)
	}
}

func BenchmarkAdd(b *testing.B) {
	c := New[int](100)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		c.Add(i)
	}
}

func BenchmarkElements(b *testing.B) {
	c := New[int](100)
	addRange(c, 0, 150)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = c.Elements()
	}
}
