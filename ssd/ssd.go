package main

import (
	"fmt"
	"strings"

	"github.com/gitchander/godigits/utils/gobits"
)

// ------------------------------------------------------------------------------
// Seven-segment display
// https://en.wikipedia.org/wiki/Seven-segment_display
// ------------------------------------------------------------------------------

//     +-----------+
//   x       a       x
// +   +-----------+   +
// |   |           |   |
// |   |           |   |
// | f |           | b |
// |   |           |   |
// |   |           |   |
// +   +-----------+   +
//   x       g       x
// +   +-----------+   +
// |   |           |   |
// |   |           |   |
// | e |           | c |
// |   |           |   |
// |   |           |   |
// +   +-----------+   +
//   x       d       x
//     +-----------+

// ------------------------------------------------------------------------------

/*

```text
   a
 f   b
   g
 e   c
   d
```

```text
    +-----------+
  x       a       x
+   +-----------+   +
|   |           |   |
|   |           |   |
| f |           | b |
|   |           |   |
|   |           |   |
+   +-----------+   +
  x       g       x
+   +-----------+   +
|   |           |   |
|   |           |   |
| e |           | c |
|   |           |   |
|   |           |   |
+   +-----------+   +
  x       d       x
    +-----------+
```

```text
    +-----------+
    |     a     |
+---+-----------+---+
|   |           |   |
|   |           |   |
| f |           | b |
|   |           |   |
|   |           |   |
+---+-----------+---+
    |     g     |
+---+-----------+---+
|   |           |   |
|   |           |   |
| e |           | c |
|   |           |   |
|   |           |   |
+---+-----------+---+
    |     d     |
    +-----------+
```

```text

     -----------
    |     a     |
 --- ----------- ---
|   |           |   |
|   |           |   |
| f |           | b |
|   |           |   |
|   |           |   |
 --- ----------- ---
    |     g     |
 --- ----------- ---
|   |           |   |
|   |           |   |
| e |           | c |
|   |           |   |
|   |           |   |
 --- ----------- ---
    |     d     |
     -----------

```

*/

//------------------------------------------------------------------------------

func charToIndex(b byte) int {
	if ('a' <= b) && (b <= 'g') {
		return int(b - 'a')
	}
	err := fmt.Errorf("invalid segment %c", b)
	panic(err)
}

func runeToIndex(r byte) int {
	if ('a' <= r) && (r <= 'g') {
		return int(r - 'a')
	}
	err := fmt.Errorf("invalid segment %c", r)
	panic(err)
}

func segmentIsOn(x uint8, b byte) bool {
	return gobits.GetBit(x, charToIndex(b)) == 1
}

func flipSegmentsVertical(x uint8) uint8 {

	var (
		f = gobits.GetBit(x, charToIndex('f'))
		b = gobits.GetBit(x, charToIndex('b'))

		e = gobits.GetBit(x, charToIndex('e'))
		c = gobits.GetBit(x, charToIndex('c'))
	)

	// f <-> b
	x = gobits.SetBit(x, charToIndex('f'), b)
	x = gobits.SetBit(x, charToIndex('b'), f)

	// e <-> c
	x = gobits.SetBit(x, charToIndex('e'), c)
	x = gobits.SetBit(x, charToIndex('c'), e)

	return x
}

// ------------------------------------------------------------------------------
func printableSSD(x uint8, prefix string) string {
	const (
		filler = ' '

		segmentCharOff = '.'
		segmentCharOn  = 'X'
	)
	const (
		xn = 4
		yn = 3
	)
	bss := make([][]byte, (1 + yn + 1 + yn + 1))
	for y := range bss {
		bs := make([]byte, (1 + xn + 1))
		for x := range bs {
			bs[x] = filler
		}
		bss[y] = bs
	}

	var c byte

	makeFillChar := func(segmentOn bool) byte {
		if segmentOn {
			return segmentCharOn
		}
		return segmentCharOff
	}

	c = makeFillChar(segmentIsOn(x, 'a'))
	for x := 0; x < xn; x++ {
		bss[0][1+x] = c
	}

	c = makeFillChar(segmentIsOn(x, 'b'))
	for y := 0; y < yn; y++ {
		bss[1+y][1+xn] = c
	}

	c = makeFillChar(segmentIsOn(x, 'c'))
	for y := 0; y < yn; y++ {
		bss[yn+2+y][1+xn] = c
	}

	c = makeFillChar(segmentIsOn(x, 'd'))
	for x := 0; x < xn; x++ {
		bss[2+2*yn][1+x] = c
	}

	c = makeFillChar(segmentIsOn(x, 'e'))
	for y := 0; y < yn; y++ {
		bss[yn+2+y][0] = c
	}

	c = makeFillChar(segmentIsOn(x, 'f'))
	for y := 0; y < yn; y++ {
		bss[1+y][0] = c
	}

	c = makeFillChar(segmentIsOn(x, 'g'))
	for x := 0; x < xn; x++ {
		bss[1+yn][1+x] = c
	}

	var b strings.Builder
	for _, bs := range bss {
		b.WriteString(prefix)
		b.WriteString(string(bs))
		b.WriteByte('\n')
	}
	return b.String()
}

func ParseSSD(s string) (uint8, error) {
	var x uint8
	for _, r := range s {
		if ('a' <= r) && (r <= 'g') {
			x |= 1 << int(r-'a')
		} else {
			if r == '_' {
				continue
			}
			return 0, fmt.Errorf("ssd value has invalid rune %U", r)
		}
	}
	return x, nil
}

func MustParseSSD(s string) uint8 {
	x, err := ParseSSD(s)
	if err != nil {
		panic(err)
	}
	return x
}

func makeDigitsMap() map[int]uint8 {
	xs := []uint8{
		0:  MustParseSSD("bcdefg"),
		1:  MustParseSSD("ef_a"),
		2:  MustParseSSD("ef_g"),
		3:  MustParseSSD("ef_d"),
		4:  MustParseSSD("ef_ag"),
		5:  MustParseSSD("ef_ad"),
		6:  MustParseSSD("ef_gd"),
		7:  MustParseSSD("ef_ab"),
		8:  MustParseSSD("ef_gb"),
		9:  MustParseSSD("ef_gc"),
		10: MustParseSSD("ef_dc"),
		11: MustParseSSD("ef_agd"),
		12: MustParseSSD("ef_abg"),
		13: MustParseSSD("ef_abd"),
		14: MustParseSSD("ef_gbd"),
		15: MustParseSSD("ef_agc"),
		16: MustParseSSD("ef_acd"),
		17: MustParseSSD("ef_gcd"),
		18: MustParseSSD("ef_abg_d"),
		19: MustParseSSD("ef_a_gcd"),
	}
	m := make(map[int]uint8)

	for i, x := range xs {
		if i == 0 {
			m[i] = x
		} else {
			m[i] = x
			m[-i] = flipSegmentsVertical(x)
		}
	}

	return m
}

var digitsMap = makeDigitsMap()

//------------------------------------------------------------------------------
