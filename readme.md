## lastn

[![CI](https://github.com/rogierlommers/lastn/actions/workflows/ci.yml/badge.svg)](https://github.com/rogierlommers/lastn/actions/workflows/ci.yml)

A tiny Go package that keeps the last n elements of any type.

- Fixed size: once full, each `Add` drops the oldest element, in constant time.
- Type-safe: `Cache[T]` is generic, so no type assertions are needed.
- Safe for concurrent use.
- `Elements` and `ElementsReversed` return copies, so later calls to `Add` don't change them.

Requires Go 1.21 or later.

```
go get github.com/rogierlommers/lastn
```

## Example

```go
package main

import (
	"fmt"
	"time"

	"github.com/rogierlommers/lastn"
)

// store any type you like
type download struct {
	timestamp time.Time
	uid       string
}

func main() {
	// keep at most 10 downloads
	c := lastn.New[download](10)

	// add 20 elements
	for i := 0; i < 20; i++ {
		c.Add(download{
			uid:       fmt.Sprintf("uid-%d", i),
			timestamp: time.Now(),
		})
	}

	// only the last 10 are kept, oldest first
	for _, d := range c.Elements() {
		fmt.Printf("uid: %s, timestamp: %s\n", d.uid, d.timestamp)
	}

	// or newest first
	newest := c.ElementsReversed()[0]
	fmt.Println("newest:", newest.uid)
}
```

## Output

```
uid: uid-10, timestamp: 2018-06-18 22:16:28.329057694 +0200 CEST m=+0.000420022
uid: uid-11, timestamp: 2018-06-18 22:16:28.329058014 +0200 CEST m=+0.000420342
...
uid: uid-19, timestamp: 2018-06-18 22:16:28.329059923 +0200 CEST m=+0.000422251
newest: uid-19
```

## API

| Function / method | Description |
| --- | --- |
| `New[T](maxElements int) *Cache[T]` | Creates an empty cache. Panics if `maxElements < 1`. |
| `Add(element T)` | Adds an element, dropping the oldest one if the cache is full. |
| `Elements() []T` | Copy of the elements, oldest first. |
| `ElementsReversed() []T` | Copy of the elements, newest first. |
| `Len() int` | Number of elements currently held. |
| `MaxElements() int` | The maximum set in `New`. |

## Upgrading from tinycache

| Before | Now |
| --- | --- |
| `import "github.com/rogierlommers/tinycache"` | `import "github.com/rogierlommers/lastn"` |
| `tinycache.NewCache(10)` | `lastn.New[YourType](10)` |
| `GetElements()` + `d.(YourType)` | `Elements()` |
| `GetElementsReversed()` | `ElementsReversed()` |
| `Count()` | `Len()` |

## License

MIT, see [LICENSE](LICENSE).
