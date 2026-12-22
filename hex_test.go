package hex_test

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
	. "github.com/gravitton/hexagon"
	"github.com/gravitton/hexagon/hextest"
)

func TestHex_Constructor(t *testing.T) {
	hextest.AssertHex(t, Pt(-1, 3), Hex{Q: -1, R: 3})
}

func TestHexFromChunkIndex(t *testing.T) {
	t.Run("the hexes hexx gives", func(t *testing.T) {
		hextest.AssertHex(t, HexFromChunkIndex(72, 5), Pt(-1, -2))
		hextest.AssertHex(t, HexFromChunkIndex(5, 2), Pt(-2, 2))
		hextest.AssertHex(t, HexFromChunkIndex(0, 3), Pt(0, 0))
	})
	t.Run("undoes ChunkIndex within the range", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, h := range testHexZero.Range(radius) {
				hextest.AssertHex(t, HexFromChunkIndex(h.ChunkIndex(radius), radius), h, strconv.Itoa(radius)+" "+h.String()+": ")
			}
		}
	})
	t.Run("wraps an index outside the range", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			area := RangeLen(radius)
			for index := range area {
				for _, turns := range []int{-3, -1, 1, 4} {
					hextest.AssertHex(t, HexFromChunkIndex(index+turns*area, radius), HexFromChunkIndex(index, radius), strconv.Itoa(radius)+" "+strconv.Itoa(index)+": ")
				}
			}
		}
	})
	t.Run("wraps the largest indices", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, index := range []int{math.MaxInt, math.MinInt} {
				hextest.AssertHex(t, HexFromChunkIndex(index, radius), HexFromChunkIndex(geom.FloorMod(index, RangeLen(radius)), radius), strconv.Itoa(radius)+" "+strconv.Itoa(index)+": ")
			}
		}
	})
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkHex = HexFromChunkIndex(0, -1)
		}, ErrNegativeChunkRadius)
	})
}

func BenchmarkHexFromChunkIndex(b *testing.B) {
	for b.Loop() {
		sinkHex = HexFromChunkIndex(100, 8)
	}
}

func FuzzHexFromChunkIndex(f *testing.F) {
	f.Add(0, 0)
	f.Add(72, 5)
	f.Add(30300, 100)

	f.Fuzz(func(t *testing.T, index, radius int) {
		if radius < 0 || radius > 1000 || index < 0 || index >= RangeLen(radius) {
			t.Skip()
		}

		hextest.AssertHex(t, HexFromChunkIndex(index, radius), hexmodOf(index, radius), strconv.Itoa(index)+" in "+strconv.Itoa(radius)+": ")
	})
}

func TestParseHex(t *testing.T) {
	t.Run("the form String prints", func(t *testing.T) {
		h, err := ParseHex("(-1,3)")
		assert.NoError(t, err)
		hextest.AssertHex(t, h, testHex)
	})
	t.Run("rejects fractional values", func(t *testing.T) {
		_, err := ParseHex("(1.5,2)")
		assert.ErrorContains(t, err, "hex: invalid q value")
	})
	t.Run("the parse error is wrapped", func(t *testing.T) {
		_, err := ParseHex("(99999999999999999999,1)")
		assert.ErrorContains(t, err, "hex: invalid q value")
		assert.ErrorIs(t, err, strconv.ErrRange)

		_, err = ParseHex("(1,b)")
		assert.ErrorContains(t, err, "hex: invalid r value")
		assert.ErrorIs(t, err, strconv.ErrSyntax)
	})
	t.Run("malformed input", func(t *testing.T) {
		for _, s := range []string{"", "()", "(1)", "(1,2,3)", "1,2", "(1,2", "1,2)", "((1,2))", "( 1,2)", "(1, 2)"} {
			_, err := ParseHex(s)
			assert.Error(t, err, s+": ")
		}
	})
	t.Run("names the type of a malformed value", func(t *testing.T) {
		_, err := ParseHex("1,2")
		assert.ErrorContains(t, err, `hex: invalid hex format "1,2"`)
	})
	t.Run("round-trips with String", func(t *testing.T) {
		for _, h := range testHex.Spiral(2) {
			parsed, err := ParseHex(h.String())
			assert.NoError(t, err)
			hextest.AssertHex(t, parsed, h, h.String()+": ")
		}
	})
}

func BenchmarkParseHex(b *testing.B) {
	for b.Loop() {
		sinkHex, _ = ParseHex("(-12,345)")
	}
}

func FuzzParseHex(f *testing.F) {
	for _, seed := range []string{"(-1,3)", "(0,0)", "(+1,-0)", "(1.5,2)", "(1,2,3)", "((1,2))", "( 1,2)", "", "(99999999999999999999,1)"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, s string) {
		message := strconv.Quote(s) + ": "

		h, err := ParseHex(s)
		if err != nil {
			hextest.AssertHex(t, h, testHexZero, message)
			return
		}

		parsed, err := ParseHex(h.String())
		assert.NoError(t, err, message)
		hextest.AssertHex(t, parsed, h, message)
	})
}

func TestRangeLen(t *testing.T) {
	t.Run("the center and its rings", func(t *testing.T) {
		assert.Equal(t, RangeLen(0), 1)
		assert.Equal(t, RangeLen(1), 7)
		assert.Equal(t, RangeLen(2), 19)
		assert.Equal(t, RangeLen(10), 331)
	})
	t.Run("negative radius holds nothing", func(t *testing.T) {
		assert.Equal(t, RangeLen(-1), 0)
		assert.Equal(t, RangeLen(-5), 0)
	})
	t.Run("the length of Range and Spiral", func(t *testing.T) {
		for n := -2; n <= 12; n++ {
			assert.Equal(t, RangeLen(n), len(testHex.Range(n)), strconv.Itoa(n)+": ")
			assert.Equal(t, RangeLen(n), len(testHex.Spiral(n)), strconv.Itoa(n)+": ")
		}
	})
	t.Run("grows by a ring each step", func(t *testing.T) {
		for n := 1; n <= 12; n++ {
			assert.Equal(t, RangeLen(n)-RangeLen(n-1), len(testHex.Ring(n)), strconv.Itoa(n)+": ")
		}
	})
}

func TestRingLen(t *testing.T) {
	t.Run("six hexes a step out", func(t *testing.T) {
		assert.Equal(t, RingLen(1), 6)
		assert.Equal(t, RingLen(2), 12)
		assert.Equal(t, RingLen(10), 60)
	})
	t.Run("zero radius is the center alone", func(t *testing.T) {
		assert.Equal(t, RingLen(0), 1)
	})
	t.Run("negative radius holds nothing", func(t *testing.T) {
		assert.Equal(t, RingLen(-1), 0)
		assert.Equal(t, RingLen(-5), 0)
	})
	t.Run("the length of Ring", func(t *testing.T) {
		for radius := -2; radius <= 12; radius++ {
			assert.Equal(t, RingLen(radius), len(testHex.Ring(radius)), strconv.Itoa(radius)+": ")
		}
	})
	t.Run("the rings add up to the range", func(t *testing.T) {
		total := 0
		for radius := 0; radius <= 12; radius++ {
			total += RingLen(radius)
			assert.Equal(t, total, RangeLen(radius), strconv.Itoa(radius)+": ")
		}
	})
}

func TestSectorLen(t *testing.T) {
	t.Run("one turn has rings of odd width", func(t *testing.T) {
		assert.Equal(t, SectorLen(0, 1), 0)
		assert.Equal(t, SectorLen(1, 1), 1)
		assert.Equal(t, SectorLen(2, 1), 4)
		assert.Equal(t, SectorLen(3, 1), 7)
		assert.Equal(t, SectorLen(4, 1), 12)
		assert.Equal(t, SectorLen(5, 1), 17)
		assert.Equal(t, SectorLen(10, 1), 60)
	})
	t.Run("zero turns is the radius", func(t *testing.T) {
		assert.Equal(t, SectorLen(0, 0), 0)
		assert.Equal(t, SectorLen(1, 0), 1)
		assert.Equal(t, SectorLen(7, 0), 7)
	})
	t.Run("wider sectors", func(t *testing.T) {
		assert.Equal(t, SectorLen(3, 2), 15)
		assert.Equal(t, SectorLen(3, 3), 19)
		assert.Equal(t, SectorLen(3, 4), 27)
		assert.Equal(t, SectorLen(3, 5), 31)
	})
	t.Run("six turns or more is the range without the center", func(t *testing.T) {
		for radius := 0; radius < 10; radius++ {
			assert.Equal(t, SectorLen(radius, 6), RangeLen(radius)-1, strconv.Itoa(radius)+": ")
			assert.Equal(t, SectorLen(radius, 9), RangeLen(radius)-1, strconv.Itoa(radius)+": ")
		}
	})
	t.Run("negative radius or turns is empty", func(t *testing.T) {
		assert.Equal(t, SectorLen(-1, 1), 0)
		assert.Equal(t, SectorLen(-5, 1), 0)
		assert.Equal(t, SectorLen(3, -1), 0)
	})
	t.Run("matches Sector", func(t *testing.T) {
		for turns := range 8 {
			for radius := 1; radius < 10; radius++ {
				assert.Equal(t, SectorLen(radius, turns), len(testHex.Sector(radius, RMinus, turns)), strconv.Itoa(turns)+" at "+strconv.Itoa(radius)+": ")
			}
		}
	})
}

func TestHex_S(t *testing.T) {
	assert.Equal(t, testHex.S(), -2)
}

func TestHex_QR(t *testing.T) {
	q, r := testHex.QR()
	assert.Equal(t, q, -1)
	assert.Equal(t, r, 3)
}

func TestHex_QRS(t *testing.T) {
	q, r, s := testHex.QRS()
	assert.Equal(t, q, -1)
	assert.Equal(t, r, 3)
	assert.Equal(t, s, -2)
}

func TestHex_Length(t *testing.T) {
	t.Run("steps from the origin", func(t *testing.T) {
		assert.Equal(t, testHex.Length(), 3)
		assert.Equal(t, testHexZero.Length(), 0)
	})
	t.Run("counts the rings of a spiral", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			assert.LessOrEqual(t, h.Length(), 3, h.String()+": ")
		}
	})
	t.Run("half the sum of the cube coordinates", func(t *testing.T) {
		for _, h := range testHex.Spiral(9) {
			q, r, s := h.QRS()
			assert.Equal(t, h.Length(), (geom.Abs(q)+geom.Abs(r)+geom.Abs(s))/2, h.String()+": ")
		}
	})
	t.Run("does not overflow where that sum would", func(t *testing.T) {
		assert.Equal(t, Pt(1<<62, 0).Length(), 1<<62)
		assert.Equal(t, Pt(-1<<62, 1<<61).Length(), 1<<62)
		assert.Equal(t, Pt(0, 0).DistanceTo(Pt(1<<62, 0)), 1<<62)
	})
}

func TestHex_Add(t *testing.T) {
	t.Run("vector sum", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Add(Pt(3, -2)), Pt(2, 1))
	})
	t.Run("commutative", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(2) {
			hextest.AssertHex(t, testHex.Add(h), h.Add(testHex), h.String()+": ")
		}
	})
	t.Run("the origin changes nothing", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Add(testHexZero), testHex)
	})
}

func TestHex_Subtract(t *testing.T) {
	t.Run("vector difference", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Subtract(Pt(3, -2)), Pt(-4, 5))
	})
	t.Run("undoes Add", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(2) {
			hextest.AssertHex(t, testHex.Add(h).Subtract(h), testHex, h.String()+": ")
		}
	})
	t.Run("of itself is the origin", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Subtract(testHex), testHexZero)
	})
}

func TestHex_Multiply(t *testing.T) {
	t.Run("positive", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Multiply(3), Pt(-3, 9))
	})
	t.Run("zero", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Multiply(0), testHexZero)
	})
	t.Run("negative", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Multiply(-1), Pt(1, -3))
		hextest.AssertHex(t, testHex.Multiply(-2), Pt(2, -6))
	})
	t.Run("scales the length", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(2) {
			for factor := -3; factor <= 3; factor++ {
				assert.Equal(t, h.Multiply(factor).Length(), geom.Abs(factor)*h.Length(), h.String()+" by "+strconv.Itoa(factor)+": ")
			}
		}
	})
}

func TestHex_Lerp(t *testing.T) {
	a := Pt(0, 0)
	b := Pt(4, -2)

	t.Run("ends and midpoint", func(t *testing.T) {
		hextest.AssertHex(t, a.Lerp(b, 0), a)
		hextest.AssertHex(t, a.Lerp(b, 1), b)
		hextest.AssertHex(t, a.Lerp(b, 0.5), Pt(2, -1))
	})
	t.Run("stays on the straight line between the two hexes", func(t *testing.T) {
		for i := range 11 {
			h := a.Lerp(b, float64(i)/10)
			assert.Equal(t, a.DistanceTo(h)+h.DistanceTo(b), a.DistanceTo(b))
		}
	})
	t.Run("panics for a non-finite t", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkHex = a.Lerp(b, math.NaN())
		}, geom.ErrNonFinite)
		assert.PanicsWith(t, func() {
			sinkHex = a.Lerp(b, math.Inf(1))
		}, geom.ErrNonFinite)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkHex = a.Lerp(b, 0.3)
		}, 0)
	})
}

func BenchmarkHex_Lerp(b *testing.B) {
	target := Pt(10, -4)

	for b.Loop() {
		sinkHex = testHexZero.Lerp(target, 0.3)
	}
}

func TestHex_Turn(t *testing.T) {
	h := Pt(3, 0)

	t.Run("zero and six steps are the identity", func(t *testing.T) {
		hextest.AssertHex(t, h.Turn(0), h)
		hextest.AssertHex(t, h.Turn(6), h)
	})
	t.Run("one step forward", func(t *testing.T) {
		hextest.AssertHex(t, h.Turn(1), Pt(-h.R, h.Q+h.R))
	})
	t.Run("one step back", func(t *testing.T) {
		hextest.AssertHex(t, h.Turn(-1), Pt(h.Q+h.R, -h.Q))
	})
	t.Run("there and back returns to the start", func(t *testing.T) {
		hextest.AssertHex(t, h.Turn(1).Turn(-1), h)
	})
	t.Run("agrees with turning the direction", func(t *testing.T) {
		for _, direction := range Directions() {
			for steps := -6; steps <= 6; steps++ {
				hextest.AssertHex(t, direction.Hex().Turn(steps), direction.Turn(steps).Hex(), direction.String()+": ")
			}
		}
	})
	t.Run("keeps the length", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			for steps := -6; steps <= 6; steps++ {
				assert.Equal(t, h.Turn(steps).Length(), h.Length(), h.String()+" by "+strconv.Itoa(steps)+": ")
			}
		}
	})
	t.Run("steps add up", func(t *testing.T) {
		for first := -6; first <= 6; first++ {
			for second := -6; second <= 6; second++ {
				hextest.AssertHex(t, testHex.Turn(first).Turn(second), testHex.Turn(first+second), strconv.Itoa(first)+" then "+strconv.Itoa(second)+": ")
			}
		}
	})
	t.Run("any step count, without overflow", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Turn(math.MaxInt), testHex.Turn(math.MaxInt%6))
		hextest.AssertHex(t, testHex.Turn(math.MinInt), testHex.Turn(math.MinInt%6))
	})
}

func BenchmarkHex_Turn(b *testing.B) {
	for b.Loop() {
		sinkHex = testHex.Turn(5)
	}
}

func TestHex_TurnAround(t *testing.T) {
	pivot := Pt(1, 1)
	h := Pt(3, 0)

	t.Run("zero and six steps are the identity", func(t *testing.T) {
		hextest.AssertHex(t, h.TurnAround(pivot, 0), h)
		hextest.AssertHex(t, h.TurnAround(pivot, 6), h)
	})
	t.Run("keeps the distance from the pivot", func(t *testing.T) {
		for steps := 1; steps <= 5; steps++ {
			assert.Equal(t, pivot.DistanceTo(h.TurnAround(pivot, steps)), pivot.DistanceTo(h))
		}
	})
	t.Run("there and back returns to the start", func(t *testing.T) {
		hextest.AssertHex(t, h.TurnAround(pivot, 1).TurnAround(pivot, -1), h)
	})
	t.Run("around the origin is Turn", func(t *testing.T) {
		hextest.AssertHex(t, h.TurnAround(testHexZero, 1), h.Turn(1))
		hextest.AssertHex(t, h.TurnAround(testHexZero, -1), h.Turn(-1))
	})
	t.Run("the pivot stays put", func(t *testing.T) {
		for steps := -6; steps <= 6; steps++ {
			hextest.AssertHex(t, pivot.TurnAround(pivot, steps), pivot, strconv.Itoa(steps)+": ")
		}
	})
	t.Run("a step carries the ring one side along", func(t *testing.T) {
		for _, radius := range []int{1, 2, 3} {
			ring := pivot.Ring(radius)
			for i, on := range ring {
				hextest.AssertHex(t, on.TurnAround(pivot, 1), ring[(i+radius)%len(ring)], on.String()+": ")
			}
		}
	})
}

func TestHex_ReflectQ(t *testing.T) {
	t.Run("swaps r and s", func(t *testing.T) {
		hextest.AssertHex(t, Pt(0, 0).ReflectQ(), Pt(0, 0))
		hextest.AssertHex(t, Pt(1, 0).ReflectQ(), Pt(1, -1))
		hextest.AssertHex(t, Pt(2, 0).ReflectQ(), Pt(2, -2))
		hextest.AssertHex(t, Pt(2, -2).ReflectQ(), Pt(2, 0))
	})
	t.Run("keeps q", func(t *testing.T) {
		assert.Equal(t, testHex.ReflectQ().Q, testHex.Q)
	})
	t.Run("twice is the identity", func(t *testing.T) {
		hextest.AssertHex(t, testHex.ReflectQ().ReflectQ(), testHex)
	})
	t.Run("keeps the length", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			assert.Equal(t, h.ReflectQ().Length(), h.Length(), h.String()+": ")
		}
	})
	t.Run("followed by ReflectR is a third of a turn", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			hextest.AssertHex(t, h.ReflectQ().ReflectR(), h.Turn(4), h.String()+": ")
		}
	})
}

func TestHex_ReflectR(t *testing.T) {
	t.Run("swaps q and s", func(t *testing.T) {
		hextest.AssertHex(t, Pt(0, 0).ReflectR(), Pt(0, 0))
		hextest.AssertHex(t, Pt(1, 0).ReflectR(), Pt(-1, 0))
		hextest.AssertHex(t, Pt(2, 0).ReflectR(), Pt(-2, 0))
		hextest.AssertHex(t, Pt(-2, 0).ReflectR(), Pt(2, 0))
	})
	t.Run("keeps r", func(t *testing.T) {
		assert.Equal(t, testHex.ReflectR().R, testHex.R)
	})
	t.Run("twice is the identity", func(t *testing.T) {
		hextest.AssertHex(t, testHex.ReflectR().ReflectR(), testHex)
	})
	t.Run("keeps the length", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			assert.Equal(t, h.ReflectR().Length(), h.Length(), h.String()+": ")
		}
	})
	t.Run("followed by ReflectS is a third of a turn", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			hextest.AssertHex(t, h.ReflectR().ReflectS(), h.Turn(4), h.String()+": ")
		}
	})
}

func TestHex_ReflectS(t *testing.T) {
	t.Run("swaps q and r", func(t *testing.T) {
		hextest.AssertHex(t, Pt(0, 0).ReflectS(), Pt(0, 0))
		hextest.AssertHex(t, Pt(1, 0).ReflectS(), Pt(0, 1))
		hextest.AssertHex(t, Pt(3, -1).ReflectS(), Pt(-1, 3))
		hextest.AssertHex(t, Pt(-1, 3).ReflectS(), Pt(3, -1))
	})
	t.Run("keeps s", func(t *testing.T) {
		assert.Equal(t, testHex.ReflectS().S(), testHex.S())
	})
	t.Run("twice is the identity", func(t *testing.T) {
		hextest.AssertHex(t, testHex.ReflectS().ReflectS(), testHex)
	})
	t.Run("keeps the length", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			assert.Equal(t, h.ReflectS().Length(), h.Length(), h.String()+": ")
		}
	})
	t.Run("followed by ReflectQ is a third of a turn", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			hextest.AssertHex(t, h.ReflectS().ReflectQ(), h.Turn(4), h.String()+": ")
		}
	})
}

func TestHex_Chunk(t *testing.T) {
	t.Run("the chunks hexx gives", func(t *testing.T) {
		hextest.AssertHex(t, Pt(23, 45).Chunk(5), Pt(-1, 7))
		hextest.AssertHex(t, Pt(3, 0).Chunk(2), Pt(1, 0))
		hextest.AssertHex(t, Pt(2, 1).Chunk(2), Pt(0, 1))
		hextest.AssertHex(t, Pt(-7, 4).Chunk(3), Pt(-1, 0))
	})
	t.Run("zero radius is the hex itself", func(t *testing.T) {
		for _, h := range testHex.Spiral(3) {
			hextest.AssertHex(t, h.Chunk(0), h, h.String()+": ")
		}
	})
	t.Run("a chunk holds exactly the range around its center", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, chunk := range testHex.Spiral(2) {
				center := chunk.ChunkCenter(radius)
				for _, h := range center.Spiral(radius + 1) {
					assert.Equal(t, h.Chunk(radius) == chunk, center.DistanceTo(h) <= radius, strconv.Itoa(radius)+" "+h.String()+": ")
				}
			}
		}
	})
	t.Run("turns with the hex", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, h := range testHex.Spiral(12) {
				for steps := range 6 {
					hextest.AssertHex(t, h.Turn(steps).Chunk(radius), h.Chunk(radius).Turn(steps), strconv.Itoa(radius)+" "+h.String()+": ")
				}
			}
		}
	})
	t.Run("far from the origin", func(t *testing.T) {
		far := Pt(-1000000, 999999)
		for _, radius := range testChunkRadii {
			hextest.AssertHex(t, far.Chunk(radius).ChunkCenter(radius).Add(far.ChunkLocal(radius)), far, strconv.Itoa(radius)+": ")
			assert.LessOrEqual(t, far.ChunkLocal(radius).Length(), radius, strconv.Itoa(radius)+": ")
		}
	})
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkHex = testHex.Chunk(-1)
		}, ErrNegativeChunkRadius)
	})
}

func BenchmarkHex_Chunk(b *testing.B) {
	for b.Loop() {
		sinkHex = testHex.Chunk(8)
	}
}

func FuzzHex_Chunk(f *testing.F) {
	f.Add(0, 0, 0)
	f.Add(23, 45, 5)
	f.Add(-1000000, 999999, 9)

	f.Fuzz(func(t *testing.T, q, r, radius int) {
		if max(geom.Abs(q), geom.Abs(r)) > 1e6 || radius < 0 || radius > 100 {
			t.Skip()
		}

		h := Pt(q, r)
		chunk := h.Chunk(radius)
		message := h.String() + " in " + strconv.Itoa(radius) + ": "
		assert.LessOrEqual(t, chunk.ChunkCenter(radius).DistanceTo(h), radius, message)
		for _, neighbor := range chunk.Neighbors() {
			assert.Greater(t, neighbor.ChunkCenter(radius).DistanceTo(h), radius, message)
		}
	})
}

func TestHex_ChunkCenter(t *testing.T) {
	t.Run("the centers hexx gives", func(t *testing.T) {
		hextest.AssertHex(t, Pt(-1, 7).ChunkCenter(5), Pt(24, 47))
		hextest.AssertHex(t, Pt(1, 0).ChunkCenter(2), Pt(5, -2))
		hextest.AssertHex(t, Pt(0, 1).ChunkCenter(2), Pt(2, 3))
	})
	t.Run("zero radius is the hex itself", func(t *testing.T) {
		for _, h := range testHex.Spiral(3) {
			hextest.AssertHex(t, h.ChunkCenter(0), h, h.String()+": ")
		}
	})
	t.Run("undone by Chunk", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, chunk := range testHex.Spiral(6) {
				hextest.AssertHex(t, chunk.ChunkCenter(radius).Chunk(radius), chunk, strconv.Itoa(radius)+" "+chunk.String()+": ")
			}
		}
	})
	t.Run("neighboring chunks have centers 2r+1 apart", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, neighbor := range testHex.Neighbors() {
				assert.Equal(t, testHex.ChunkCenter(radius).DistanceTo(neighbor.ChunkCenter(radius)), 2*radius+1, strconv.Itoa(radius)+" "+neighbor.String()+": ")
			}
		}
	})
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkHex = testHex.ChunkCenter(-1)
		}, ErrNegativeChunkRadius)
	})
}

func TestHex_ChunkLocal(t *testing.T) {
	t.Run("the local hexes hexx gives", func(t *testing.T) {
		hextest.AssertHex(t, Pt(23, 45).ChunkLocal(5), Pt(-1, -2))
		hextest.AssertHex(t, Pt(3, 0).ChunkLocal(2), Pt(-2, 2))
		hextest.AssertHex(t, Pt(-7, 4).ChunkLocal(3), Pt(0, 1))
	})
	t.Run("zero radius is the origin", func(t *testing.T) {
		for _, h := range testHex.Spiral(3) {
			hextest.AssertHex(t, h.ChunkLocal(0), Pt(0, 0), h.String()+": ")
		}
	})
	t.Run("added to the center of the chunk is the hex", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, h := range testHex.Spiral(12) {
				hextest.AssertHex(t, h.Chunk(radius).ChunkCenter(radius).Add(h.ChunkLocal(radius)), h, strconv.Itoa(radius)+" "+h.String()+": ")
			}
		}
	})
	t.Run("keeps a hex within the range", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, h := range testHexZero.Range(radius) {
				hextest.AssertHex(t, h.ChunkLocal(radius), h, strconv.Itoa(radius)+" "+h.String()+": ")
			}
		}
	})
	t.Run("wraps every chunk onto the range once", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, chunk := range testHex.Spiral(2) {
				local := make([]Hex, 0, RangeLen(radius))
				for _, h := range chunk.ChunkCenter(radius).Range(radius) {
					local = append(local, h.ChunkLocal(radius))
				}
				slices.SortFunc(local, Hex.Compare)
				assert.Equal(t, local, testHexZero.Range(radius), strconv.Itoa(radius)+" "+chunk.String()+": ")
			}
		}
	})
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkHex = testHex.ChunkLocal(-1)
		}, ErrNegativeChunkRadius)
	})
}

func TestHex_ChunkIndex(t *testing.T) {
	t.Run("the indices hexx gives", func(t *testing.T) {
		assert.Equal(t, Pt(23, 45).ChunkIndex(5), 72)
		assert.Equal(t, Pt(3, 0).ChunkIndex(2), 5)
		assert.Equal(t, Pt(-7, 4).ChunkIndex(3), 1)
	})
	t.Run("zero at the center", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, chunk := range testHex.Spiral(2) {
				assert.Equal(t, chunk.ChunkCenter(radius).ChunkIndex(radius), 0, strconv.Itoa(radius)+" "+chunk.String()+": ")
			}
		}
	})
	t.Run("the index of ChunkLocal", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			for _, h := range testHex.Spiral(12) {
				assert.Equal(t, h.ChunkIndex(radius), h.ChunkLocal(radius).ChunkIndex(radius), strconv.Itoa(radius)+" "+h.String()+": ")
			}
		}
	})
	t.Run("numbers every chunk from zero once", func(t *testing.T) {
		for _, radius := range testChunkRadii {
			want := make([]int, RangeLen(radius))
			for index := range want {
				want[index] = index
			}
			for _, chunk := range testHex.Spiral(2) {
				indices := make([]int, 0, RangeLen(radius))
				for _, h := range chunk.ChunkCenter(radius).Range(radius) {
					indices = append(indices, h.ChunkIndex(radius))
				}
				slices.Sort(indices)
				assert.Equal(t, indices, want, strconv.Itoa(radius)+" "+chunk.String()+": ")
			}
		}
	})
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkInt = testHex.ChunkIndex(-1)
		}, ErrNegativeChunkRadius)
	})
}

func BenchmarkHex_ChunkIndex(b *testing.B) {
	for b.Loop() {
		sinkInt = testHex.ChunkIndex(8)
	}
}

func TestHex_Neighbor(t *testing.T) {
	t.Run("one step in each direction", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Neighbor(SMinus), Pt(0, 3))
		hextest.AssertHex(t, testHex.Neighbor(RPlus), Pt(-1, 4))
		hextest.AssertHex(t, testHex.Neighbor(QMinus), Pt(-2, 4))
		hextest.AssertHex(t, testHex.Neighbor(SPlus), Pt(-2, 3))
		hextest.AssertHex(t, testHex.Neighbor(RMinus), Pt(-1, 2))
		hextest.AssertHex(t, testHex.Neighbor(QPlus), Pt(0, 2))
	})
	t.Run("out-of-range directions wrap", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Neighbor(Direction(6)), Pt(0, 3))
		hextest.AssertHex(t, testHex.Neighbor(Direction(-2)), Pt(-1, 2))
	})
	t.Run("none steps nowhere", func(t *testing.T) {
		hextest.AssertHex(t, testHex.Neighbor(DirectionNone), testHex)
	})
	t.Run("the opposite direction steps back", func(t *testing.T) {
		for _, direction := range Directions() {
			hextest.AssertHex(t, testHex.Neighbor(direction).Neighbor(direction.Opposite()), testHex, direction.String()+": ")
		}
	})
}

func TestHex_Neighbors(t *testing.T) {
	t.Run("by increasing angle", func(t *testing.T) {
		assert.Equal(t, testHex.Neighbors(), [6]Hex{Pt(0, 3), Pt(-1, 4), Pt(-2, 4), Pt(-2, 3), Pt(-1, 2), Pt(0, 2)})
	})
	t.Run("every neighbor is one step away", func(t *testing.T) {
		for _, neighbor := range testHex.Neighbors() {
			assert.Equal(t, testHex.DistanceTo(neighbor), 1)
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkHex = testHex.Neighbors()[0]
		}, 0)
	})
}

func BenchmarkHex_Neighbors(b *testing.B) {
	for b.Loop() {
		sinkHex = testHex.Neighbors()[0]
	}
}

func TestHex_DiagonalNeighbor(t *testing.T) {
	t.Run("two steps between two neighbors", func(t *testing.T) {
		hextest.AssertHex(t, testHexZero.DiagonalNeighbor(SMinus), Pt(1, 1))
		hextest.AssertHex(t, testHexZero.DiagonalNeighbor(RPlus), Pt(-1, 2))
		hextest.AssertHex(t, testHexZero.DiagonalNeighbor(QMinus), Pt(-2, 1))
		hextest.AssertHex(t, testHexZero.DiagonalNeighbor(SPlus), Pt(-1, -1))
		hextest.AssertHex(t, testHexZero.DiagonalNeighbor(RMinus), Pt(1, -2))
		hextest.AssertHex(t, testHexZero.DiagonalNeighbor(QPlus), Pt(2, -1))
	})
	t.Run("beside the neighbor of the direction and of the one after", func(t *testing.T) {
		for _, direction := range Directions() {
			diagonal := testHex.DiagonalNeighbor(direction)
			assert.Equal(t, testHex.DistanceTo(diagonal), 2, direction.String()+": ")
			assert.Equal(t, testHex.Neighbor(direction).DistanceTo(diagonal), 1, direction.String()+": ")
			assert.Equal(t, testHex.Neighbor(direction.Turn(1)).DistanceTo(diagonal), 1, direction.String()+": ")
		}
	})
	t.Run("a turn carries it to the next diagonal", func(t *testing.T) {
		for _, direction := range Directions() {
			hextest.AssertHex(t, testHex.DiagonalNeighbor(direction).TurnAround(testHex, 1), testHex.DiagonalNeighbor(direction.Turn(1)), direction.String()+": ")
		}
	})
	t.Run("the opposite direction steps back", func(t *testing.T) {
		for _, direction := range Directions() {
			hextest.AssertHex(t, testHex.DiagonalNeighbor(direction).DiagonalNeighbor(direction.Opposite()), testHex, direction.String()+": ")
		}
	})
	t.Run("out-of-range directions wrap", func(t *testing.T) {
		hextest.AssertHex(t, testHexZero.DiagonalNeighbor(Direction(6)), Pt(1, 1))
		hextest.AssertHex(t, testHexZero.DiagonalNeighbor(Direction(-2)), Pt(1, -2))
	})
	t.Run("none steps nowhere", func(t *testing.T) {
		hextest.AssertHex(t, testHex.DiagonalNeighbor(DirectionNone), testHex)
	})
}

func TestHex_DiagonalNeighbors(t *testing.T) {
	t.Run("by increasing angle", func(t *testing.T) {
		assert.Equal(t, testHexZero.DiagonalNeighbors(), [6]Hex{Pt(1, 1), Pt(-1, 2), Pt(-2, 1), Pt(-1, -1), Pt(1, -2), Pt(2, -1)})
	})
	t.Run("reads DiagonalNeighbor by direction", func(t *testing.T) {
		diagonals := testHex.DiagonalNeighbors()
		for i, direction := range Directions() {
			hextest.AssertHex(t, diagonals[i], testHex.DiagonalNeighbor(direction), direction.String()+": ")
		}
	})
	t.Run("every other hex of the second ring, from the second", func(t *testing.T) {
		ring := testHex.Ring(2)
		for i, diagonal := range testHex.DiagonalNeighbors() {
			hextest.AssertHex(t, diagonal, ring[2*i+1])
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkHex = testHex.DiagonalNeighbors()[0]
		}, 0)
	})
}

func BenchmarkHex_DiagonalNeighbors(b *testing.B) {
	for b.Loop() {
		sinkHex = testHex.DiagonalNeighbors()[0]
	}
}

func TestHex_Range(t *testing.T) {
	t.Run("negative radius is nil", func(t *testing.T) {
		assert.Equal(t, testHexZero.Range(-1), nil)
	})
	t.Run("zero radius is the center", func(t *testing.T) {
		assert.Equal(t, testHexZero.Range(0), []Hex{Pt(0, 0)})
	})
	t.Run("radius one", func(t *testing.T) {
		assert.Equal(t, testHexZero.Range(1), []Hex{Pt(-1, 0), Pt(-1, 1), Pt(0, -1), Pt(0, 0), Pt(0, 1), Pt(1, -1), Pt(1, 0)})
	})
	t.Run("counts and fills its capacity", func(t *testing.T) {
		for _, n := range []int{1, 2, 3, 5, 10, 20} {
			hexes := testHex.Range(n)
			assert.Equal(t, len(hexes), RangeLen(n))
			assert.Equal(t, cap(hexes), len(hexes))
		}
	})
	t.Run("every hex is within the radius", func(t *testing.T) {
		for _, h := range testHex.Range(3) {
			assert.LessOrEqual(t, testHex.DistanceTo(h), 3)
		}
	})
	t.Run("holds exactly the hexes within the radius", func(t *testing.T) {
		hexes := testHex.Range(3)
		for _, h := range testHex.Spiral(5) {
			assert.Equal(t, slices.Contains(hexes, h), testHex.DistanceTo(h) <= 3, h.String()+": ")
		}
	})
	t.Run("ordered like Compare", func(t *testing.T) {
		assert.True(t, slices.IsSortedFunc(testHex.Range(3), Hex.Compare))
	})
	t.Run("allocates once", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkHexes = testHex.Range(3)
		}, 1)
	})
}

func BenchmarkHex_Range(b *testing.B) {
	for b.Loop() {
		sinkHexes = testHex.Range(10)
	}
}

func TestHex_RangeSeq(t *testing.T) {
	t.Run("yields the hexes of Range in order", func(t *testing.T) {
		for _, n := range []int{0, 1, 2, 5} {
			assert.Equal(t, slices.Collect(testHex.RangeSeq(n)), testHex.Range(n), strconv.Itoa(n)+": ")
		}
	})
	t.Run("negative radius yields nothing", func(t *testing.T) {
		for range testHex.RangeSeq(-1) {
			assert.Fail(t, "yielded a hex")
		}
	})
	t.Run("stops when the loop breaks", func(t *testing.T) {
		for _, n := range []int{0, 1, 3} {
			for stop := range len(testHex.Range(n)) {
				walked := 0
				for range testHex.RangeSeq(n) {
					if walked == stop {
						break
					}
					walked++
				}
				assert.Equal(t, walked, stop, strconv.Itoa(n)+": ")
			}
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			for h := range testHex.RangeSeq(3) {
				sinkHex = h
			}
		}, 0)
	})
	t.Run("slices.AppendSeq allocates nothing with room", func(t *testing.T) {
		buffer := make([]Hex, 0, RangeLen(3))
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHex.RangeSeq(3))
		}, 0)
	})
}

func BenchmarkHex_RangeSeq(b *testing.B) {
	for b.Loop() {
		for h := range testHex.RangeSeq(10) {
			sinkHex = h
		}
	}
}

func TestHex_Ring(t *testing.T) {
	t.Run("negative radius is nil", func(t *testing.T) {
		assert.Equal(t, testHexZero.Ring(-1), nil)
	})
	t.Run("zero radius is the center", func(t *testing.T) {
		assert.Equal(t, testHexZero.Ring(0), []Hex{Pt(0, 0)})
	})
	t.Run("radius one from the SMinus corner", func(t *testing.T) {
		assert.Equal(t, testHexZero.Ring(1), []Hex{Pt(1, 0), Pt(0, 1), Pt(-1, 1), Pt(-1, 0), Pt(0, -1), Pt(1, -1)})
	})
	t.Run("radius one is the neighbors in order", func(t *testing.T) {
		neighbors := testHex.Neighbors()
		assert.Equal(t, testHex.Ring(1), neighbors[:])
	})
	t.Run("counts and fills its capacity", func(t *testing.T) {
		for _, radius := range []int{1, 2, 3, 5, 10} {
			ring := testHex.Ring(radius)
			assert.Equal(t, len(ring), RingLen(radius))
			assert.Equal(t, cap(ring), len(ring))
		}
	})
	t.Run("holds exactly the hexes at the radius", func(t *testing.T) {
		ring := testHex.Ring(3)
		for _, h := range testHex.Range(5) {
			assert.Equal(t, slices.Contains(ring, h), testHex.DistanceTo(h) == 3, h.String()+": ")
		}
	})
	t.Run("steps between neighbors and closes on itself", func(t *testing.T) {
		ring := testHex.Ring(3)
		for i, h := range ring {
			assert.Equal(t, h.DistanceTo(ring[(i+1)%len(ring)]), 1, h.String()+": ")
		}
	})
	t.Run("allocates once", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkHexes = testHex.Ring(3)
		}, 1)
	})
}

func BenchmarkHex_Ring(b *testing.B) {
	for b.Loop() {
		sinkHexes = testHex.Ring(10)
	}
}

func TestHex_RingSeq(t *testing.T) {
	t.Run("yields the hexes of Ring in order", func(t *testing.T) {
		for _, radius := range []int{0, 1, 2, 5} {
			assert.Equal(t, slices.Collect(testHex.RingSeq(radius)), testHex.Ring(radius), strconv.Itoa(radius)+": ")
		}
	})
	t.Run("negative radius yields nothing", func(t *testing.T) {
		for range testHex.RingSeq(-1) {
			assert.Fail(t, "yielded a hex")
		}
	})
	t.Run("stops when the loop breaks", func(t *testing.T) {
		for _, radius := range []int{0, 1, 3} {
			for stop := range len(testHex.Ring(radius)) {
				walked := 0
				for range testHex.RingSeq(radius) {
					if walked == stop {
						break
					}
					walked++
				}
				assert.Equal(t, walked, stop, strconv.Itoa(radius)+": ")
			}
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			for h := range testHex.RingSeq(3) {
				sinkHex = h
			}
		}, 0)
	})
	t.Run("slices.AppendSeq allocates nothing with room", func(t *testing.T) {
		buffer := make([]Hex, 0, RingLen(3))
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHex.RingSeq(3))
		}, 0)
	})
}

func BenchmarkHex_RingSeq(b *testing.B) {
	for b.Loop() {
		for h := range testHex.RingSeq(10) {
			sinkHex = h
		}
	}
}

func TestHex_Spiral(t *testing.T) {
	t.Run("negative radius is nil", func(t *testing.T) {
		assert.Equal(t, testHexZero.Spiral(-1), nil)
	})
	t.Run("zero radius is the center", func(t *testing.T) {
		assert.Equal(t, testHexZero.Spiral(0), []Hex{Pt(0, 0)})
	})
	t.Run("radius one is the center and its ring", func(t *testing.T) {
		assert.Equal(t, testHexZero.Spiral(1), []Hex{Pt(0, 0), Pt(0, 1), Pt(-1, 1), Pt(-1, 0), Pt(0, -1), Pt(1, -1), Pt(1, 0)})
	})
	t.Run("holds the hexes of Range", func(t *testing.T) {
		for _, n := range []int{1, 2, 3, 5} {
			spiral := testHex.Spiral(n)
			assert.Equal(t, cap(spiral), len(spiral))

			slices.SortFunc(spiral, Hex.Compare)
			assert.Equal(t, spiral, testHex.Range(n))
		}
	})
	t.Run("every hex is a neighbor of the one before", func(t *testing.T) {
		spiral := testHex.Spiral(6)
		for i := 1; i < len(spiral); i++ {
			assert.Equal(t, spiral[i-1].DistanceTo(spiral[i]), 1, spiral[i].String()+": ")
		}
	})
	t.Run("every ring ends where Ring starts", func(t *testing.T) {
		for radius := range 6 {
			spiral := testHex.Spiral(radius)
			assert.Equal(t, spiral[len(spiral)-1], testHex.Ring(radius)[0], strconv.Itoa(radius)+": ")
		}
	})
	t.Run("nearest first", func(t *testing.T) {
		spiral := testHex.Spiral(3)
		for i := 1; i < len(spiral); i++ {
			assert.LessOrEqual(t, testHex.DistanceTo(spiral[i-1]), testHex.DistanceTo(spiral[i]))
		}
	})
	t.Run("allocates once", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkHexes = testHex.Spiral(3)
		}, 1)
	})
}

func BenchmarkHex_Spiral(b *testing.B) {
	for b.Loop() {
		sinkHexes = testHex.Spiral(10)
	}
}

func TestHex_SpiralSeq(t *testing.T) {
	t.Run("yields the hexes of Spiral in order", func(t *testing.T) {
		for _, radius := range []int{0, 1, 2, 5} {
			assert.Equal(t, slices.Collect(testHex.SpiralSeq(radius)), testHex.Spiral(radius), strconv.Itoa(radius)+": ")
		}
	})
	t.Run("negative radius yields nothing", func(t *testing.T) {
		for range testHex.SpiralSeq(-1) {
			assert.Fail(t, "yielded a hex")
		}
	})
	t.Run("the largest radius walks outward until the loop breaks", func(t *testing.T) {
		nearest := testHex.Spiral(2)
		walked := make([]Hex, 0, len(nearest))
		for h := range testHex.SpiralSeq(math.MaxInt) {
			walked = append(walked, h)
			if len(walked) == len(nearest) {
				break
			}
		}

		assert.Equal(t, walked, nearest)
	})
	t.Run("stops when the loop breaks", func(t *testing.T) {
		for _, radius := range []int{0, 1, 3} {
			for stop := range len(testHex.Spiral(radius)) {
				walked := 0
				for range testHex.SpiralSeq(radius) {
					if walked == stop {
						break
					}
					walked++
				}
				assert.Equal(t, walked, stop, strconv.Itoa(radius)+": ")
			}
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			for h := range testHex.SpiralSeq(3) {
				sinkHex = h
			}
		}, 0)
	})
	t.Run("slices.AppendSeq allocates nothing with room", func(t *testing.T) {
		buffer := make([]Hex, 0, RangeLen(3))
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHex.SpiralSeq(3))
		}, 0)
	})
}

func BenchmarkHex_SpiralSeq(b *testing.B) {
	for b.Loop() {
		for h := range testHex.SpiralSeq(10) {
			sinkHex = h
		}
	}
}

func TestHex_Circle(t *testing.T) {
	t.Run("negative radius is nil", func(t *testing.T) {
		assert.Equal(t, testHexZero.Circle(-0.5), nil)
	})
	t.Run("radius under one is the center", func(t *testing.T) {
		for _, radius := range []float64{0, 0.5, 0.99} {
			assert.Equal(t, testHex.Circle(radius), []Hex{testHex}, strconv.FormatFloat(radius, 'g', -1, 64)+": ")
		}
	})
	t.Run("a whole radius under seven is the range of that radius", func(t *testing.T) {
		for radius := range 7 {
			assert.Equal(t, testHex.Circle(float64(radius)), testHex.Range(radius), strconv.Itoa(radius)+": ")
		}
	})
	t.Run("radius seven bulges past the range", func(t *testing.T) {
		assert.Greater(t, len(testHex.Circle(7)), RangeLen(7))
	})
	t.Run("the computed distance of a hex includes it", func(t *testing.T) {
		circle := testHex.Circle(math.Sqrt(3))
		assert.Equal(t, len(circle), 13)
		for _, diagonal := range testHex.DiagonalNeighbors() {
			assert.True(t, slices.Contains(circle, diagonal), diagonal.String()+": ")
		}
	})
	t.Run("holds exactly the hexes within the radius", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			assert.Equal(t, testHex.Circle(radius), circleOf(testHex, radius), strconv.FormatFloat(radius, 'g', -1, 64)+": ")
		}
	})
	t.Run("lies between the range of the radius and the range it reaches across", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			circle := testHex.Circle(radius)
			inner, outer := int(radius), int(2*radius/math.Sqrt(3))
			message := strconv.FormatFloat(radius, 'g', -1, 64) + ": "
			for _, h := range testHex.Range(inner) {
				assert.True(t, slices.Contains(circle, h), message+h.String()+": ")
			}
			for _, h := range circle {
				assert.LessOrEqual(t, testHex.DistanceTo(h), outer, message+h.String()+": ")
			}
		}
	})
	t.Run("the same under every sixth-turn about the hex", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			circle := testHex.Circle(radius)
			for steps := range 6 {
				turned := make([]Hex, 0, len(circle))
				for _, h := range circle {
					turned = append(turned, h.TurnAround(testHex, steps))
				}
				slices.SortFunc(turned, Hex.Compare)
				assert.Equal(t, turned, circle, strconv.FormatFloat(radius, 'g', -1, 64)+" by "+strconv.Itoa(steps)+": ")
			}
		}
	})
	t.Run("grows with the radius", func(t *testing.T) {
		for i := 1; i < len(testCircleRadii); i++ {
			larger := testHex.Circle(testCircleRadii[i])
			for _, h := range testHex.Circle(testCircleRadii[i-1]) {
				assert.True(t, slices.Contains(larger, h), h.String()+": ")
			}
		}
	})
	t.Run("fills its capacity", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			circle := testHex.Circle(radius)
			assert.Equal(t, cap(circle), len(circle), strconv.FormatFloat(radius, 'g', -1, 64)+": ")
		}
	})
	t.Run("ordered like Compare", func(t *testing.T) {
		assert.True(t, slices.IsSortedFunc(testHex.Circle(6.5), Hex.Compare))
	})
	t.Run("panics for a non-finite radius", func(t *testing.T) {
		for _, radius := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			assert.PanicsWith(t, func() {
				sinkHexes = testHex.Circle(radius)
			}, geom.ErrNonFinite)
		}
	})
	t.Run("allocates once", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkHexes = testHex.Circle(6.5)
		}, 1)
	})
}

func BenchmarkHex_Circle(b *testing.B) {
	for b.Loop() {
		sinkHexes = testHex.Circle(10.5)
	}
}

func FuzzHex_Circle(f *testing.F) {
	f.Add(0, 0, 0.0)
	f.Add(-1, 3, 6.5)
	f.Add(40, -17, 1.7320508075688772)
	f.Add(-1000000, 999999, 23.9)

	f.Fuzz(func(t *testing.T, q, r int, radius float64) {
		if max(geom.Abs(q), geom.Abs(r)) > 1e6 || !geom.IsFinite(radius) || radius < -1 || radius > 30 {
			t.Skip()
		}

		center := Pt(q, r)
		assert.Equal(t, center.Circle(radius), circleOf(center, radius), center.String()+" within "+strconv.FormatFloat(radius, 'g', -1, 64)+": ")
	})
}

func TestHex_CircleSeq(t *testing.T) {
	t.Run("yields the hexes of Circle in order", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			assert.Equal(t, slices.Collect(testHex.CircleSeq(radius)), testHex.Circle(radius), strconv.FormatFloat(radius, 'g', -1, 64)+": ")
		}
	})
	t.Run("negative radius yields nothing", func(t *testing.T) {
		for range testHex.CircleSeq(-0.5) {
			assert.Fail(t, "yielded a hex")
		}
	})
	t.Run("stops when the loop breaks", func(t *testing.T) {
		for _, radius := range []float64{0, 1, 2.5} {
			for stop := range len(testHex.Circle(radius)) {
				walked := 0
				for range testHex.CircleSeq(radius) {
					if walked == stop {
						break
					}
					walked++
				}
				assert.Equal(t, walked, stop, strconv.FormatFloat(radius, 'g', -1, 64)+": ")
			}
		}
	})
	t.Run("panics for a non-finite radius when the walk starts", func(t *testing.T) {
		walk := testHex.CircleSeq(math.NaN())
		assert.PanicsWith(t, func() {
			for h := range walk {
				sinkHex = h
			}
		}, geom.ErrNonFinite)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			for h := range testHex.CircleSeq(6.5) {
				sinkHex = h
			}
		}, 0)
	})
	t.Run("slices.AppendSeq allocates nothing with room", func(t *testing.T) {
		buffer := make([]Hex, 0, len(testHex.Circle(6.5)))
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHex.CircleSeq(6.5))
		}, 0)
	})
}

func BenchmarkHex_CircleSeq(b *testing.B) {
	for b.Loop() {
		for h := range testHex.CircleSeq(10.5) {
			sinkHex = h
		}
	}
}

func TestHex_Sector(t *testing.T) {
	t.Run("a radius under one gives nil", func(t *testing.T) {
		assert.Nil(t, testHex.Sector(0, SMinus, 1))
		assert.Nil(t, testHex.Sector(-1, SMinus, 1))
	})
	t.Run("negative turns give nil", func(t *testing.T) {
		assert.Nil(t, testHex.Sector(3, SMinus, -1))
	})
	t.Run("DirectionNone gives nil", func(t *testing.T) {
		assert.Nil(t, testHex.Sector(3, DirectionNone, 1))
	})
	t.Run("ring by ring by increasing angle", func(t *testing.T) {
		assert.Equal(t, testHexZero.Sector(1, SMinus, 1), []Hex{Pt(1, 0)})
		assert.Equal(t, testHexZero.Sector(2, SMinus, 1), []Hex{Pt(1, 0), Pt(2, -1), Pt(2, 0), Pt(1, 1)})
		assert.Equal(t, testHexZero.Sector(3, SMinus, 1), []Hex{Pt(1, 0), Pt(2, -1), Pt(2, 0), Pt(1, 1), Pt(3, -1), Pt(3, 0), Pt(2, 1)})
		assert.Equal(t, testHexZero.Sector(2, SMinus, 2), []Hex{Pt(1, -1), Pt(1, 0), Pt(0, 1), Pt(2, -2), Pt(2, -1), Pt(2, 0), Pt(1, 1), Pt(0, 2)})
	})
	t.Run("zero turns is the ray along the direction", func(t *testing.T) {
		assert.Equal(t, testHexZero.Sector(3, RPlus, 0), []Hex{Pt(0, 1), Pt(0, 2), Pt(0, 3)})
	})
	t.Run("six turns or more is the range without the hex", func(t *testing.T) {
		spiral := testHex.Spiral(5)[1:]
		slices.SortFunc(spiral, Hex.Compare)
		for _, turns := range []int{6, 7, 100} {
			sector := testHex.Sector(5, QPlus, turns)
			slices.SortFunc(sector, Hex.Compare)
			assert.Equal(t, sector, spiral, strconv.Itoa(turns)+": ")
		}
	})
	t.Run("a full ring starts opposite the direction", func(t *testing.T) {
		sector := testHex.Sector(2, QPlus, 6)
		assert.Equal(t, sector[0], testHex.Add(QPlus.Opposite().Hex()))
		assert.Equal(t, sector[RingLen(1)], testHex.Add(QPlus.Opposite().Hex().Multiply(2)))
	})
	t.Run("a direction wraps", func(t *testing.T) {
		assert.Equal(t, testHex.Sector(4, Direction(7), 1), testHex.Sector(4, RPlus, 1))
	})
	t.Run("is the hexes within half the turns of the axis", func(t *testing.T) {
		for turns := range 8 {
			for _, direction := range Directions() {
				sector := testHex.Sector(9, direction, turns)
				for h := range testHex.RangeSeq(9) {
					q, r := h.Subtract(testHex).Turn(-int(direction)).QR()
					angle := math.Atan2(math.Sqrt(3)*float64(r), float64(2*q+r))
					inside := h != testHex && math.Abs(angle) <= float64(turns)*math.Pi/6+1e-9
					assert.Equal(t, slices.Contains(sector, h), inside, strconv.Itoa(turns)+" "+direction.String()+" at "+h.String()+": ")
				}
			}
		}
	})
	t.Run("is the same on both sides of its axis", func(t *testing.T) {
		for turns := range 8 {
			sector := testHexZero.Sector(9, SMinus, turns)
			mirrored := make([]Hex, 0, len(sector))
			for _, h := range sector {
				mirrored = append(mirrored, h.ReflectR().Turn(3))
			}
			slices.SortFunc(sector, Hex.Compare)
			slices.SortFunc(mirrored, Hex.Compare)

			assert.Equal(t, mirrored, sector, strconv.Itoa(turns)+": ")
		}
	})
	t.Run("a ring is as wide as the turns reach", func(t *testing.T) {
		for turns := range 8 {
			for _, direction := range Directions() {
				sector := testHex.Sector(9, direction, turns)
				for ring := 1; ring <= 9; ring++ {
					count := 0
					for _, h := range sector {
						if testHex.DistanceTo(h) == ring {
							count++
						}
					}
					assert.Equal(t, count, min(1+2*(turns*ring/2), RingLen(ring)), strconv.Itoa(turns)+" "+direction.String()+" at "+strconv.Itoa(ring)+": ")
				}
			}
		}
	})
	t.Run("of one turn, the nearest direction is its own, or the one before on a border", func(t *testing.T) {
		for _, direction := range Directions() {
			for _, h := range testHex.Sector(9, direction, 1) {
				nearest := testHex.DirectionTo(h)
				assert.Contains(t, []Direction{direction, direction.Turn(-1)}, nearest, h.String()+": ")
			}
		}
	})
	t.Run("six of one turn cover the range, and only a border is in two", func(t *testing.T) {
		for _, radius := range []int{1, 2, 3, 8} {
			times := map[Hex]int{}
			for _, direction := range Directions() {
				for _, h := range testHex.Sector(radius, direction, 1) {
					times[h]++
				}
			}

			for h := range testHex.RangeSeq(radius) {
				_, r, _ := h.Subtract(testHex).Turn(-int(testHex.DirectionTo(h))).QRS()
				switch {
				case h == testHex:
					assert.Equal(t, times[h], 0)
				case 2*geom.Abs(r) == testHex.DistanceTo(h):
					assert.Equal(t, times[h], 2, h.String()+": ")
				default:
					assert.Equal(t, times[h], 1, h.String()+": ")
				}
			}
		}
	})
	t.Run("the next hex of a ring is a neighbor, and rings grow outward", func(t *testing.T) {
		for turns := range 8 {
			for _, direction := range Directions() {
				sector := testHex.Sector(9, direction, turns)
				for i := 1; i < len(sector); i++ {
					previous, next := testHex.DistanceTo(sector[i-1]), testHex.DistanceTo(sector[i])
					assert.Contains(t, []int{previous, previous + 1}, next, strconv.Itoa(turns)+" at "+sector[i].String()+": ")
					if next == previous {
						assert.Equal(t, sector[i-1].DistanceTo(sector[i]), 1, strconv.Itoa(turns)+" at "+sector[i].String()+": ")
					}
				}
			}
		}
	})
	t.Run("turns with its direction", func(t *testing.T) {
		for turns := range 8 {
			for _, direction := range Directions() {
				for i, h := range testHexZero.Sector(7, direction, turns) {
					assert.Equal(t, h.Turn(1), testHexZero.Sector(7, direction.Turn(1), turns)[i], strconv.Itoa(turns)+" at "+h.String()+": ")
				}
			}
		}
	})
	t.Run("allocates once at its length", func(t *testing.T) {
		for _, turns := range []int{0, 1, 4, 6} {
			assert.Equal(t, cap(testHex.Sector(5, QPlus, turns)), SectorLen(5, turns), strconv.Itoa(turns)+": ")
			assert.Allocates(t, func() {
				sinkHexes = testHex.Sector(5, QPlus, turns)
			}, 1)
		}
	})
}

func BenchmarkHex_Sector(b *testing.B) {
	for b.Loop() {
		sinkHexes = testHex.Sector(10, QPlus, 1)
	}
}

func TestHex_SectorSeq(t *testing.T) {
	t.Run("yields the hexes of Sector in order", func(t *testing.T) {
		for _, turns := range []int{0, 1, 3, 6} {
			for _, radius := range []int{1, 2, 5} {
				assert.Equal(t, slices.Collect(testHex.SectorSeq(radius, RMinus, turns)), testHex.Sector(radius, RMinus, turns), strconv.Itoa(turns)+" at "+strconv.Itoa(radius)+": ")
			}
		}
	})
	t.Run("a radius under one, negative turns and DirectionNone yield nothing", func(t *testing.T) {
		for range testHex.SectorSeq(0, SMinus, 1) {
			assert.Fail(t, "yielded a hex")
		}
		for range testHex.SectorSeq(-1, SMinus, 1) {
			assert.Fail(t, "yielded a hex")
		}
		for range testHex.SectorSeq(3, SMinus, -1) {
			assert.Fail(t, "yielded a hex")
		}
		for range testHex.SectorSeq(3, DirectionNone, 1) {
			assert.Fail(t, "yielded a hex")
		}
	})
	t.Run("stops when the loop breaks", func(t *testing.T) {
		for stop := range SectorLen(4, 1) {
			walked := 0
			for range testHex.SectorSeq(4, SPlus, 1) {
				if walked == stop {
					break
				}
				walked++
			}
			assert.Equal(t, walked, stop)
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			for h := range testHex.SectorSeq(4, SPlus, 1) {
				sinkHex = h
			}
		}, 0)
	})
	t.Run("slices.AppendSeq allocates nothing with room", func(t *testing.T) {
		buffer := make([]Hex, 0, SectorLen(4, 1))
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHex.SectorSeq(4, SPlus, 1))
		}, 0)
	})
}

func TestHex_SectorContains(t *testing.T) {
	t.Run("the hexes of the cone", func(t *testing.T) {
		assert.True(t, testHexZero.SectorContains(2, SMinus, 1, Pt(1, 0)))
		assert.True(t, testHexZero.SectorContains(2, SMinus, 1, Pt(2, -1)))
		assert.True(t, testHexZero.SectorContains(2, SMinus, 1, Pt(1, 1)))
		assert.False(t, testHexZero.SectorContains(2, SMinus, 1, Pt(1, -1)))
		assert.False(t, testHexZero.SectorContains(2, SMinus, 1, Pt(3, 0)))
	})
	t.Run("leaves the hex itself out", func(t *testing.T) {
		assert.False(t, testHex.SectorContains(3, SMinus, 6, testHex))
	})
	t.Run("a radius under one, negative turns and DirectionNone contain nothing", func(t *testing.T) {
		assert.False(t, testHexZero.SectorContains(0, SMinus, 1, Pt(1, 0)))
		assert.False(t, testHexZero.SectorContains(3, SMinus, -1, Pt(1, 0)))
		assert.False(t, testHexZero.SectorContains(3, DirectionNone, 1, Pt(1, 0)))
	})
	t.Run("agrees with Sector", func(t *testing.T) {
		all := Directions()
		directions := append(all[:], DirectionNone, Direction(7), Direction(-2))
		for radius := -1; radius <= 6; radius++ {
			for turns := -1; turns <= 8; turns++ {
				for _, direction := range directions {
					sector := testHex.Sector(radius, direction, turns)
					for h := range testHex.RangeSeq(max(radius, 0) + 1) {
						assert.Equal(t, testHex.SectorContains(radius, direction, turns, h), slices.Contains(sector, h), strconv.Itoa(radius)+" "+strconv.Itoa(turns)+" "+direction.String()+" at "+h.String()+": ")
					}
				}
			}
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkBool = testHex.SectorContains(9, QPlus, 3, Pt(5, -9))
		}, 0)
	})
}

func BenchmarkHex_SectorContains(b *testing.B) {
	for b.Loop() {
		sinkBool = testHex.SectorContains(9, QPlus, 3, Pt(5, -9))
	}
}

func TestHex_DistanceTo(t *testing.T) {
	t.Run("steps between hexes", func(t *testing.T) {
		assert.Equal(t, testHex.DistanceTo(Pt(0, 3)), 1)
		assert.Equal(t, testHex.DistanceTo(Pt(1, 6)), 5)
		assert.Equal(t, testHex.DistanceTo(testHex), 0)
	})
	t.Run("symmetric", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			assert.Equal(t, testHex.DistanceTo(h), h.DistanceTo(testHex), h.String()+": ")
		}
	})
	t.Run("unchanged by moving both hexes", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(3) {
			assert.Equal(t, testHex.Add(h).DistanceTo(h), testHex.Length(), h.String()+": ")
		}
	})
	t.Run("never longer through a third hex", func(t *testing.T) {
		target := Pt(2, -3)
		for _, via := range testHexZero.Spiral(4) {
			assert.LessOrEqual(t, testHex.DistanceTo(target), testHex.DistanceTo(via)+via.DistanceTo(target), via.String()+": ")
		}
	})
}

func BenchmarkHex_DistanceTo(b *testing.B) {
	target := Pt(10, -4)

	for b.Loop() {
		sinkInt = testHex.DistanceTo(target)
	}
}

func TestHex_DirectionTo(t *testing.T) {
	t.Run("the direction of a neighbor", func(t *testing.T) {
		for _, direction := range Directions() {
			assert.Equal(t, testHex.DirectionTo(testHex.Neighbor(direction)), direction, direction.String()+": ")
		}
	})
	t.Run("the nearest direction of a distant hex", func(t *testing.T) {
		assert.Equal(t, testHexZero.DirectionTo(Pt(5, -1)), SMinus)
		assert.Equal(t, testHexZero.DirectionTo(Pt(5, 1)), SMinus)
		assert.Equal(t, testHexZero.DirectionTo(Pt(1, 5)), RPlus)
		assert.Equal(t, testHexZero.DirectionTo(Pt(-4, -1)), SPlus)
		assert.Equal(t, testHexZero.DirectionTo(Pt(3, -7)), RMinus)
	})
	t.Run("a diagonal takes the direction it is named by", func(t *testing.T) {
		for _, direction := range Directions() {
			assert.Equal(t, testHex.DirectionTo(testHex.DiagonalNeighbor(direction)), direction, direction.String()+": ")
		}
	})
	t.Run("the hex itself has no direction", func(t *testing.T) {
		assert.Equal(t, testHex.DirectionTo(testHex), DirectionNone)
	})
	t.Run("the same along the whole ray", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(4) {
			for _, factor := range []int{2, 7, 1000} {
				assert.Equal(t, testHexZero.DirectionTo(h.Multiply(factor)), testHexZero.DirectionTo(h), h.String()+" by "+strconv.Itoa(factor)+": ")
			}
		}
	})
	t.Run("turns with the target", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(4)[1:] {
			for steps := -6; steps <= 6; steps++ {
				assert.Equal(t, testHexZero.DirectionTo(h.Turn(steps)), testHexZero.DirectionTo(h).Turn(steps), h.String()+" by "+strconv.Itoa(steps)+": ")
			}
		}
	})
	t.Run("within a twelfth of a turn of the angle to the target", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(4)[1:] {
			x := geom.Sqrt3 * (float64(h.Q) + float64(h.R)/2)
			y := 1.5 * float64(h.R)
			gap := geom.NormalizeAngle(math.Atan2(y, x)-testHexZero.DirectionTo(h).Angle()+geom.Pi) - geom.Pi

			assert.LessOrEqual(t, math.Abs(gap), geom.Pi/6+geom.Delta, h.String()+": ")
		}
	})
	t.Run("the first step of the line is that way or beside it", func(t *testing.T) {
		for _, h := range testHex.Spiral(4)[1:] {
			first := testHex.DirectionTo(testHex.LineTo(h)[1])
			towards := testHex.DirectionTo(h)

			assert.Contains(t, []Direction{towards, towards.Turn(1), towards.Turn(-1)}, first, h.String()+": ")
		}
	})
}

func BenchmarkHex_DirectionTo(b *testing.B) {
	target := Pt(10, -4)

	for b.Loop() {
		sinkDirection = testHex.DirectionTo(target)
	}
}

func TestHex_LineTo(t *testing.T) {
	t.Run("straight lines from the origin", func(t *testing.T) {
		assert.Equal(t, testHexZero.LineTo(Pt(3, 0)), []Hex{Pt(0, 0), Pt(1, 0), Pt(2, 0), Pt(3, 0)})
		assert.Equal(t, testHexZero.LineTo(Pt(2, -1)), []Hex{Pt(0, 0), Pt(1, 0), Pt(2, -1)})
		assert.Equal(t, testHexZero.LineTo(Pt(-2, 1)), []Hex{Pt(0, 0), Pt(-1, 1), Pt(-2, 1)})
		assert.Equal(t, testHexZero.LineTo(Pt(4, -2)), []Hex{Pt(0, 0), Pt(1, 0), Pt(2, -1), Pt(3, -1), Pt(4, -2)})
		assert.Equal(t, testHexZero.LineTo(Pt(-4, 2)), []Hex{Pt(0, 0), Pt(-1, 1), Pt(-2, 1), Pt(-3, 2), Pt(-4, 2)})
	})
	t.Run("to itself is one hex", func(t *testing.T) {
		assert.Equal(t, testHexZero.LineTo(testHexZero), []Hex{Pt(0, 0)})
		assert.Equal(t, testHex.LineTo(testHex), []Hex{testHex})
	})
	t.Run("steps between neighbors from end to end", func(t *testing.T) {
		for _, target := range testHex.Spiral(4) {
			line := testHex.LineTo(target)
			assert.Equal(t, len(line), testHex.DistanceTo(target)+1)
			assert.Equal(t, cap(line), len(line))
			assert.Equal(t, line[0], testHex)
			assert.Equal(t, line[len(line)-1], target)

			for i := 1; i < len(line); i++ {
				assert.Equal(t, line[i-1].DistanceTo(line[i]), 1)
			}
		}
	})
	t.Run("reversed is the line back", func(t *testing.T) {
		for _, source := range testHexZero.Spiral(4) {
			for _, target := range testHexZero.Spiral(4) {
				back := target.LineTo(source)
				slices.Reverse(back)
				assert.Equal(t, source.LineTo(target), back, source.String()+" to "+target.String()+": ")
			}
		}
	})
	t.Run("allocates once", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkHexes = testHexZero.LineTo(Pt(4, -1))
		}, 1)
	})
}

func BenchmarkHex_LineTo(b *testing.B) {
	for b.Loop() {
		sinkHexes = testHexZero.LineTo(Pt(10, -4))
	}
}

func FuzzHex_LineTo(f *testing.F) {
	f.Add(0, 0, 4, -2)
	f.Add(-1, 3, 3, -3)
	f.Add(7, -12, 0, 0)
	f.Add(-1000000, 999999, -40, 17)

	f.Fuzz(func(t *testing.T, q, r, stepQ, stepR int) {
		if max(geom.Abs(q), geom.Abs(r)) > 1e6 || max(geom.Abs(stepQ), geom.Abs(stepR)) > 60 {
			t.Skip()
		}

		source := Pt(q, r)
		target := source.Add(Pt(stepQ, stepR))
		line := source.LineTo(target)
		distance := source.DistanceTo(target)
		message := source.String() + " to " + target.String() + ": "

		assert.Equal(t, len(line), distance+1, message)
		assert.Equal(t, line[0], source, message)
		assert.Equal(t, line[distance], target, message)

		for i, h := range line {
			assert.Equal(t, source.DistanceTo(h), i, message)
			assert.Equal(t, h.DistanceTo(target), distance-i, message)
		}

		back := target.LineTo(source)
		slices.Reverse(back)
		assert.Equal(t, line, back, message)
	})
}

func TestHex_LineToSeq(t *testing.T) {
	t.Run("yields the hexes of LineTo in order", func(t *testing.T) {
		for _, target := range testHex.Spiral(4) {
			assert.Equal(t, slices.Collect(testHex.LineToSeq(target)), testHex.LineTo(target), target.String()+": ")
		}
	})
	t.Run("to itself yields the one hex", func(t *testing.T) {
		assert.Equal(t, slices.Collect(testHex.LineToSeq(testHex)), []Hex{testHex})
	})
	t.Run("stops when the loop breaks", func(t *testing.T) {
		target := Pt(4, -1)
		for stop := range len(testHexZero.LineTo(target)) {
			walked := 0
			for range testHexZero.LineToSeq(target) {
				if walked == stop {
					break
				}
				walked++
			}
			assert.Equal(t, walked, stop)
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			for h := range testHexZero.LineToSeq(Pt(4, -1)) {
				sinkHex = h
			}
		}, 0)
	})
	t.Run("slices.AppendSeq allocates nothing with room", func(t *testing.T) {
		buffer := make([]Hex, 0, 5)
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHexZero.LineToSeq(Pt(4, -1)))
		}, 0)
	})
}

func BenchmarkHex_LineToSeq(b *testing.B) {
	target := Pt(10, -4)

	for b.Loop() {
		for h := range testHexZero.LineToSeq(target) {
			sinkHex = h
		}
	}
}

func TestHex_HasLineOfSight(t *testing.T) {
	t.Run("clear without blockers", func(t *testing.T) {
		assert.True(t, testHexZero.HasLineOfSight(Pt(3, 0), nil))
		assert.True(t, testHexZero.HasLineOfSight(testHexZero, nil))
	})
	t.Run("blocked between", func(t *testing.T) {
		assert.False(t, testHexZero.HasLineOfSight(Pt(3, 0), among([]Hex{Pt(1, 0)})))
		assert.False(t, testHexZero.HasLineOfSight(Pt(3, 0), among([]Hex{Pt(2, 0)})))
	})
	t.Run("a blocker beyond the target is ignored", func(t *testing.T) {
		assert.True(t, testHexZero.HasLineOfSight(Pt(2, 0), among([]Hex{Pt(3, 0)})))
	})
	t.Run("the endpoints never block", func(t *testing.T) {
		assert.True(t, testHexZero.HasLineOfSight(Pt(3, 0), among([]Hex{Pt(3, 0)})))
		assert.True(t, testHexZero.HasLineOfSight(Pt(3, 0), among([]Hex{testHexZero})))
		assert.True(t, testHexZero.HasLineOfSight(testHexZero, among([]Hex{testHexZero})))
		assert.True(t, testHexZero.HasLineOfSight(Pt(1, 0), among([]Hex{testHexZero, Pt(1, 0)})))
	})
	t.Run("clear to itself and to a neighbor whatever blocks", func(t *testing.T) {
		everything := func(Hex) bool {
			return true
		}

		assert.True(t, testHex.HasLineOfSight(testHex, everything))
		for _, neighbor := range testHex.Neighbors() {
			assert.True(t, testHex.HasLineOfSight(neighbor, everything), neighbor.String()+": ")
		}
	})
	t.Run("blocked exactly by the hexes the segment runs through", func(t *testing.T) {
		for _, target := range testHexZero.Spiral(4) {
			for _, h := range testHexZero.Range(5) {
				if h == testHexZero || h == target {
					continue
				}
				assert.Equal(t, testHexZero.HasLineOfSight(target, among([]Hex{h})), !runsThrough(testHexZero, target, h), target.String()+" past "+h.String()+": ")
			}
		}
	})
	t.Run("a hex clipped at a corner blocks though it is off the LineTo", func(t *testing.T) {
		assert.NotContains(t, testHexZero.LineTo(Pt(3, 1)), Pt(2, 0))
		assert.False(t, testHexZero.HasLineOfSight(Pt(3, 1), among([]Hex{Pt(2, 0)})))
	})
	t.Run("a hex met at one corner does not block", func(t *testing.T) {
		assert.True(t, testHexZero.HasLineOfSight(Pt(4, 1), among([]Hex{Pt(1, 1)})))
		assert.False(t, testHexZero.HasLineOfSight(Pt(4, 1), among([]Hex{Pt(1, 0)})))
		assert.False(t, testHexZero.HasLineOfSight(Pt(4, 1), among([]Hex{Pt(2, 0)})))
	})
	t.Run("along an edge only both hexes beside it block", func(t *testing.T) {
		for _, direction := range Directions() {
			target := testHex.DiagonalNeighbor(direction)
			before, after := testHex.Neighbor(direction), testHex.Neighbor(direction.Turn(1))

			assert.True(t, testHex.HasLineOfSight(target, among([]Hex{before})), direction.String()+": ")
			assert.True(t, testHex.HasLineOfSight(target, among([]Hex{after})), direction.String()+": ")
			assert.False(t, testHex.HasLineOfSight(target, among([]Hex{before, after})), direction.String()+": ")
			assert.False(t, testHex.HasLineOfSight(target, among([]Hex{after, before})), direction.String()+": ")
		}
	})
	t.Run("two hexes beside different edges leave the gap open", func(t *testing.T) {
		for _, direction := range Directions() {
			middle := testHex.DiagonalNeighbor(direction)
			target := middle.DiagonalNeighbor(direction)
			near, far := testHex.Neighbor(direction), middle.Neighbor(direction.Turn(1))

			assert.True(t, testHex.HasLineOfSight(target, among([]Hex{near, far})), direction.String()+": ")
			assert.False(t, testHex.HasLineOfSight(target, among([]Hex{middle})), direction.String()+": ")
			assert.False(t, testHex.HasLineOfSight(target, among([]Hex{far, middle.Neighbor(direction)})), direction.String()+": ")
		}
	})
	t.Run("another blocker never opens the view", func(t *testing.T) {
		target := Pt(4, -1)
		for _, first := range testHexZero.Range(4) {
			for _, second := range testHexZero.Range(4) {
				if !testHexZero.HasLineOfSight(target, among([]Hex{first})) {
					assert.False(t, testHexZero.HasLineOfSight(target, among([]Hex{first, second})), first.String()+" and "+second.String()+": ")
				}
			}
		}
	})
	t.Run("exact far from the origin", func(t *testing.T) {
		far := Pt(1<<28, -1<<27)
		for _, target := range testHexZero.Spiral(3) {
			for _, h := range testHexZero.Range(4) {
				assert.Equal(t, far.Add(testHexZero).HasLineOfSight(far.Add(target), among([]Hex{far.Add(h)})), testHexZero.HasLineOfSight(target, among([]Hex{h})), target.String()+" past "+h.String()+": ")
			}
		}
	})
	t.Run("exact across a long segment", func(t *testing.T) {
		target := Pt(1<<14, 0)

		assert.False(t, testHexZero.HasLineOfSight(target, among([]Hex{Pt(1<<13, 0)})))
		assert.True(t, testHexZero.HasLineOfSight(target, among([]Hex{Pt(1<<13, 1)})))
	})
	t.Run("sees the same both ways", func(t *testing.T) {
		for _, source := range testHexZero.Spiral(2) {
			for _, target := range testHexZero.Spiral(2) {
				for _, h := range testHexZero.Spiral(3) {
					blocking := []Hex{h}
					assert.Equal(t, source.HasLineOfSight(target, among(blocking)), target.HasLineOfSight(source, among(blocking)), source.String()+" to "+target.String()+" past "+h.String()+": ")
				}
			}
		}
	})
	t.Run("asks only about hexes between the two, a few each step", func(t *testing.T) {
		for _, target := range testHexZero.Spiral(6) {
			asked := 0
			testHexZero.HasLineOfSight(target, func(h Hex) bool {
				asked++
				assert.NotEqual(t, h, testHexZero, target.String()+" asked about "+h.String()+": ")
				assert.NotEqual(t, h, target, target.String()+" asked about "+h.String()+": ")
				assert.LessOrEqual(t, testHexZero.DistanceTo(h)+h.DistanceTo(target), testHexZero.DistanceTo(target)+1, target.String()+" asked about "+h.String()+": ")

				return false
			})
			assert.LessOrEqual(t, asked, 2*testHexZero.DistanceTo(target), target.String()+": ")
		}
	})
	t.Run("asks about a hex at most once and only about one that can block", func(t *testing.T) {
		for _, stride := range []int{1, 2, 3} {
			blocking := everyNth(testHexZero.Range(7), stride)
			for _, target := range testHexZero.Spiral(6) {
				asked := map[Hex]int{}
				testHexZero.HasLineOfSight(target, func(h Hex) bool {
					asked[h]++

					return slices.Contains(blocking, h)
				})

				for h, times := range asked {
					// A hex the segment only touches at a corner blocks neither alone nor with
					// the neighbor beside it.
					blocks := !testHexZero.HasLineOfSight(target, among([]Hex{h}))
					for _, neighbor := range h.Neighbors() {
						blocks = blocks || !testHexZero.HasLineOfSight(target, among([]Hex{h, neighbor})) && testHexZero.HasLineOfSight(target, among([]Hex{neighbor}))
					}

					assert.Equal(t, times, 1, target.String()+" asked about "+h.String()+": ")
					assert.True(t, blocks, target.String()+" asked about "+h.String()+": ")
				}
			}
		}
	})
	t.Run("stops at the first blocker", func(t *testing.T) {
		asked := 0
		assert.False(t, testHexZero.HasLineOfSight(Pt(6, 0), func(h Hex) bool {
			asked++

			return true
		}))
		assert.Equal(t, asked, 1)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		blocked := among([]Hex{Pt(9, 9)})
		assert.Allocates(t, func() {
			sinkBool = testHexZero.HasLineOfSight(Pt(4, -1), blocked)
		}, 0)
	})
}

func BenchmarkHex_HasLineOfSight(b *testing.B) {
	blocked := among(testHexZero.Ring(5))

	for b.Loop() {
		sinkBool = testHexZero.HasLineOfSight(Pt(10, -4), blocked)
	}
}

func FuzzHex_HasLineOfSight(f *testing.F) {
	f.Add(0, 0, 4, -1, 2, -1, 3, 3)
	f.Add(-1, 3, 3, 1, 2, 0, 1, 1)
	f.Add(7, -12, 2, 2, 1, 0, 0, 1)
	f.Add(0, 0, 4, -2, 1, 0, 1, -1)
	f.Add(-1000000, 999999, -40, 17, -20, 9, -21, 9)

	f.Fuzz(func(t *testing.T, q, r, stepQ, stepR, firstQ, firstR, secondQ, secondR int) {
		if max(geom.Abs(q), geom.Abs(r)) > 1e6 || max(geom.Abs(stepQ), geom.Abs(stepR), geom.Abs(firstQ), geom.Abs(firstR), geom.Abs(secondQ), geom.Abs(secondR)) > 60 {
			t.Skip()
		}

		source, step := Pt(q, r), Pt(stepQ, stepR)
		blocks := []Hex{Pt(firstQ, firstR), Pt(secondQ, secondR)}
		target, blockers := source.Add(step), []Hex{source.Add(blocks[0]), source.Add(blocks[1])}
		sees := source.HasLineOfSight(target, among(blockers))
		message := source.String() + " to " + target.String() + " past " + blockers[0].String() + " and " + blockers[1].String() + ": "

		assert.Equal(t, target.HasLineOfSight(source, among(blockers)), sees, message)
		assert.Equal(t, testHexZero.HasLineOfSight(step, among(blocks)), sees, message)
		assert.Equal(t, testHexZero.HasLineOfSight(step.ReflectQ(), among([]Hex{blocks[0].ReflectQ(), blocks[1].ReflectQ()})), sees, message)
		for steps := 1; steps < 6; steps++ {
			assert.Equal(t, testHexZero.HasLineOfSight(step.Turn(steps), among([]Hex{blocks[0].Turn(steps), blocks[1].Turn(steps)})), sees, message)
		}

		if !sees {
			assert.True(t, slices.ContainsFunc(blockers, func(blocker Hex) bool {
				return source.DistanceTo(blocker)+blocker.DistanceTo(target) <= source.DistanceTo(target)+1
			}), message)
		}
	})
}

func TestHex_FieldOfView(t *testing.T) {
	everything := func(Hex) bool {
		return true
	}

	t.Run("a negative radius sees nothing", func(t *testing.T) {
		assert.Nil(t, testHex.FieldOfView(-1, everything))
	})
	t.Run("a zero radius sees the hex alone", func(t *testing.T) {
		assert.Equal(t, testHex.FieldOfView(0, everything), []Hex{testHex})
	})
	t.Run("a nil blocked shows every ring", func(t *testing.T) {
		assert.Equal(t, testHex.FieldOfView(4, nil), ringsOf(testHex, 4))
	})
	t.Run("the neighbors are visible whatever blocks", func(t *testing.T) {
		assert.Equal(t, testHex.FieldOfView(5, everything), ringsOf(testHex, 1))
	})
	t.Run("a hex hides those behind it and is visible itself", func(t *testing.T) {
		visible := testHexZero.FieldOfView(3, among([]Hex{Pt(1, 0)}))
		assert.Contains(t, visible, Pt(1, 0))
		assert.NotContains(t, visible, Pt(2, 0))
		assert.NotContains(t, visible, Pt(3, 0))
		assert.Contains(t, visible, Pt(1, 1))
	})
	t.Run("an edge is closed by the two hexes beside it together", func(t *testing.T) {
		assert.Contains(t, testHexZero.FieldOfView(2, among([]Hex{Pt(1, 0)})), Pt(1, 1))
		assert.Contains(t, testHexZero.FieldOfView(2, among([]Hex{Pt(0, 1)})), Pt(1, 1))
		assert.NotContains(t, testHexZero.FieldOfView(2, among([]Hex{Pt(1, 0), Pt(0, 1)})), Pt(1, 1))
	})
	t.Run("agrees with HasLineOfSight over the spiral", func(t *testing.T) {
		for _, source := range []Hex{testHexZero, testHex, Pt(40, -17)} {
			for _, radius := range []int{1, 2, 3, 7, 16, 33} {
				for _, modulus := range []int{1, 2, 3, 4, 5, 7, 11, 23, 97} {
					blocked := scattered(modulus)
					assert.Equal(t, source.FieldOfView(radius, blocked), seenAmong(source, ringsOf(source, radius), blocked), source.String()+" within "+strconv.Itoa(radius)+" past one in "+strconv.Itoa(modulus)+": ")
				}
			}
		}
	})
	t.Run("asks about a hex once and never about the source or the last ring", func(t *testing.T) {
		for _, modulus := range []int{2, 5, 11, 97} {
			asked := map[Hex]int{}
			testHex.FieldOfView(12, func(hex Hex) bool {
				asked[hex]++

				return scattered(modulus)(hex)
			})

			for hex, times := range asked {
				assert.Equal(t, times, 1, hex.String()+": ")
				assert.Greater(t, testHex.DistanceTo(hex), 0, hex.String()+": ")
				assert.Less(t, testHex.DistanceTo(hex), 12, hex.String()+": ")
			}
		}
	})
	t.Run("allocates the result at the length of the range and the sweep", func(t *testing.T) {
		blocked := scattered(11)
		assert.Equal(t, cap(testHexZero.FieldOfView(10, blocked)), RangeLen(10))
		assert.Allocates(t, func() {
			sinkHexes = testHexZero.FieldOfView(10, blocked)
		}, 2)
	})
}

func BenchmarkHex_FieldOfView(b *testing.B) {
	blocked := scattered(11)

	for b.Loop() {
		sinkHexes = testHexZero.FieldOfView(40, blocked)
	}
}

func FuzzHex_FieldOfView(f *testing.F) {
	f.Add(0, 0, 6, 1, 0, 2)
	f.Add(-1, 3, 12, 7, 13, 11)
	f.Add(40, -17, 20, 3, -5, 4)
	f.Add(-1000000, 999999, 9, 1, 1, 3)

	f.Fuzz(func(t *testing.T, q, r, radius, factorQ, factorR, modulus int) {
		if max(geom.Abs(q), geom.Abs(r), geom.Abs(factorQ), geom.Abs(factorR)) > 1e6 || radius < 0 || radius > 24 || modulus < 1 || modulus > 1000 {
			t.Skip()
		}

		source := Pt(q, r)
		blocked := func(hex Hex) bool {
			return geom.FloorMod(hex.Q*factorQ+hex.R*factorR, modulus) == 0
		}

		assert.Equal(t, source.FieldOfView(radius, blocked), seenAmong(source, ringsOf(source, radius), blocked), source.String()+" within "+strconv.Itoa(radius)+": ")
	})
}

func TestHex_FieldOfViewSeq(t *testing.T) {
	blocked := scattered(5)

	t.Run("yields the hexes of FieldOfView in order", func(t *testing.T) {
		assert.Equal(t, slices.Collect(testHexZero.FieldOfViewSeq(6, blocked)), testHexZero.FieldOfView(6, blocked))
	})
	t.Run("stops when the loop breaks", func(t *testing.T) {
		for stop := range len(testHexZero.FieldOfView(6, blocked)) {
			walked := 0
			for range testHexZero.FieldOfViewSeq(6, blocked) {
				if walked == stop {
					break
				}
				walked++
			}
			assert.Equal(t, walked, stop)
		}
	})
	t.Run("allocates the sweep alone", func(t *testing.T) {
		assert.Allocates(t, func() {
			for h := range testHexZero.FieldOfViewSeq(6, blocked) {
				sinkHex = h
			}
		}, 1)
	})
	t.Run("slices.AppendSeq allocates the sweep alone with room", func(t *testing.T) {
		buffer := make([]Hex, 0, RangeLen(6))
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHexZero.FieldOfViewSeq(6, blocked))
		}, 1)
	})
	t.Run("allocates the sweep once however many shadows it holds", func(t *testing.T) {
		// A blocker on an axis casts a shadow into both wedges beside it, which these rings
		// have on every axis: eleven shadows after the second ring.
		axes := among([]Hex{Pt(0, 1), Pt(-1, 1), Pt(0, -1), Pt(2, 0), Pt(0, 2), Pt(-2, 2), Pt(-2, 0), Pt(2, -2)})
		buffer := make([]Hex, 0, RangeLen(12))
		for _, blocked := range []func(Hex) bool{axes, scattered(2), scattered(3)} {
			for radius := 2; radius <= 12; radius++ {
				assert.Allocates(t, func() {
					sinkHexes = slices.AppendSeq(buffer, testHexZero.FieldOfViewSeq(radius, blocked))
				}, 1, "within "+strconv.Itoa(radius)+": ")
			}
		}
	})
	t.Run("slices.AppendSeq allocates nothing where nothing can hide", func(t *testing.T) {
		buffer := make([]Hex, 0, RangeLen(6))
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHexZero.FieldOfViewSeq(6, nil))
			sinkHexes = slices.AppendSeq(buffer, testHexZero.FieldOfViewSeq(1, blocked))
		}, 0)
	})
}

func TestHex_FieldOfViewSector(t *testing.T) {
	everything := func(Hex) bool {
		return true
	}

	t.Run("a radius under one sees nothing", func(t *testing.T) {
		assert.Nil(t, testHex.FieldOfViewSector(0, QPlus, 2, everything))
		assert.Nil(t, testHex.FieldOfViewSector(-1, QPlus, 2, everything))
	})
	t.Run("negative turns see nothing", func(t *testing.T) {
		assert.Nil(t, testHex.FieldOfViewSector(4, QPlus, -1, everything))
	})
	t.Run("DirectionNone sees nothing", func(t *testing.T) {
		assert.Nil(t, testHex.FieldOfViewSector(4, DirectionNone, 2, everything))
	})
	t.Run("a nil blocked shows the sector", func(t *testing.T) {
		for turns := range 8 {
			assert.Equal(t, testHex.FieldOfViewSector(5, QPlus, turns, nil), testHex.Sector(5, QPlus, turns), strconv.Itoa(turns)+" turns: ")
		}
	})
	t.Run("the nearest ring is visible whatever blocks", func(t *testing.T) {
		assert.Equal(t, testHex.FieldOfViewSector(5, RMinus, 3, everything), testHex.Sector(1, RMinus, 3))
	})
	t.Run("a hex outside closes a border edge together with the one inside", func(t *testing.T) {
		assert.Contains(t, testHexZero.FieldOfViewSector(2, SMinus, 1, among([]Hex{Pt(1, 0)})), Pt(1, 1))
		assert.Contains(t, testHexZero.FieldOfViewSector(2, SMinus, 1, among([]Hex{Pt(0, 1)})), Pt(1, 1))
		assert.NotContains(t, testHexZero.FieldOfViewSector(2, SMinus, 1, among([]Hex{Pt(1, 0), Pt(0, 1)})), Pt(1, 1))
	})
	t.Run("agrees with HasLineOfSight over the sector", func(t *testing.T) {
		for _, source := range []Hex{testHexZero, Pt(40, -17)} {
			for _, radius := range []int{1, 2, 3, 7, 12} {
				for turns := range 8 {
					for _, direction := range Directions() {
						for _, modulus := range []int{1, 2, 3, 5, 11, 97} {
							blocked := scattered(modulus)
							message := source.String() + " within " + strconv.Itoa(radius) + " " + direction.String() + " " + strconv.Itoa(turns) + " past one in " + strconv.Itoa(modulus) + ": "
							assert.Equal(t, source.FieldOfViewSector(radius, direction, turns, blocked), seenAmong(source, source.Sector(radius, direction, turns), blocked), message)
						}
					}
				}
			}
		}
	})
	t.Run("holds the hexes of FieldOfView the sector contains", func(t *testing.T) {
		blocked := scattered(3)
		for turns := range 8 {
			for _, direction := range Directions() {
				var expected []Hex
				for _, hex := range testHex.FieldOfView(9, blocked) {
					if testHex.SectorContains(9, direction, turns, hex) {
						expected = append(expected, hex)
					}
				}

				actual := testHex.FieldOfViewSector(9, direction, turns, blocked)
				slices.SortFunc(expected, Hex.Compare)
				slices.SortFunc(actual, Hex.Compare)
				assert.Equal(t, actual, expected, direction.String()+" "+strconv.Itoa(turns)+": ")
			}
		}
	})
	t.Run("asks once, never about the last ring, and outside only beside a border edge", func(t *testing.T) {
		for turns := range 8 {
			for _, direction := range Directions() {
				for _, modulus := range []int{2, 5, 11} {
					asked := map[Hex]int{}
					testHex.FieldOfViewSector(12, direction, turns, func(hex Hex) bool {
						asked[hex]++

						return scattered(modulus)(hex)
					})

					for hex, times := range asked {
						message := direction.String() + " " + strconv.Itoa(turns) + " " + hex.String() + ": "
						ring := testHex.DistanceTo(hex)
						assert.Equal(t, times, 1, message)
						assert.Greater(t, ring, 0, message)
						assert.Less(t, ring, 12, message)
						assert.True(t, testHex.SectorContains(12, direction, turns, hex) || turns%2 == 1 && ring%2 == 1 && besideOnRing(testHex, hex, 12, direction, turns), message)
					}
				}
			}
		}
	})
	t.Run("asks about fewer hexes than FieldOfView", func(t *testing.T) {
		count := func(asked *int) func(Hex) bool {
			return func(hex Hex) bool {
				*asked++

				return scattered(11)(hex)
			}
		}

		var cone, field int
		testHexZero.FieldOfViewSector(20, QPlus, 1, count(&cone))
		testHexZero.FieldOfView(20, count(&field))
		assert.Less(t, 3*cone, field, strconv.Itoa(cone)+" of "+strconv.Itoa(field)+": ")
	})
	t.Run("allocates the result at the length of the sector and the sweep", func(t *testing.T) {
		blocked := scattered(11)
		assert.Equal(t, cap(testHexZero.FieldOfViewSector(10, QPlus, 3, blocked)), SectorLen(10, 3))
		assert.Allocates(t, func() {
			sinkHexes = testHexZero.FieldOfViewSector(10, QPlus, 3, blocked)
		}, 2)
	})
}

func BenchmarkHex_FieldOfViewSector(b *testing.B) {
	blocked := scattered(11)

	for b.Loop() {
		sinkHexes = testHexZero.FieldOfViewSector(40, QPlus, 1, blocked)
	}
}

func FuzzHex_FieldOfViewSector(f *testing.F) {
	f.Add(0, 0, 6, 0, 1, 1, 0, 2)
	f.Add(-1, 3, 12, 3, 3, 7, 13, 11)
	f.Add(40, -17, 20, 5, 5, 3, -5, 4)
	f.Add(-1000000, 999999, 9, 1, 2, 1, 1, 3)

	f.Fuzz(func(t *testing.T, q, r, radius, direction, turns, factorQ, factorR, modulus int) {
		if max(geom.Abs(q), geom.Abs(r), geom.Abs(factorQ), geom.Abs(factorR)) > 1e6 || radius < 0 || radius > 24 || geom.Abs(direction) > 12 || turns < -1 || turns > 8 || modulus < 1 || modulus > 1000 {
			t.Skip()
		}

		source := Pt(q, r)
		blocked := func(hex Hex) bool {
			return geom.FloorMod(hex.Q*factorQ+hex.R*factorR, modulus) == 0
		}

		message := source.String() + " within " + strconv.Itoa(radius) + " " + strconv.Itoa(direction) + " " + strconv.Itoa(turns) + ": "
		assert.Equal(t, source.FieldOfViewSector(radius, Direction(direction), turns, blocked), seenAmong(source, source.Sector(radius, Direction(direction), turns), blocked), message)
	})
}

func TestHex_FieldOfViewSectorSeq(t *testing.T) {
	blocked := scattered(5)

	t.Run("yields the hexes of FieldOfViewSector in order", func(t *testing.T) {
		assert.Equal(t, slices.Collect(testHexZero.FieldOfViewSectorSeq(6, RPlus, 3, blocked)), testHexZero.FieldOfViewSector(6, RPlus, 3, blocked))
	})
	t.Run("yields nothing for negative turns or DirectionNone", func(t *testing.T) {
		assert.Equal(t, len(slices.Collect(testHexZero.FieldOfViewSectorSeq(6, RPlus, -1, blocked))), 0)
		assert.Equal(t, len(slices.Collect(testHexZero.FieldOfViewSectorSeq(6, DirectionNone, 3, blocked))), 0)
	})
	t.Run("stops when the loop breaks", func(t *testing.T) {
		for stop := range len(testHexZero.FieldOfViewSector(6, RPlus, 3, blocked)) {
			walked := 0
			for range testHexZero.FieldOfViewSectorSeq(6, RPlus, 3, blocked) {
				if walked == stop {
					break
				}
				walked++
			}
			assert.Equal(t, walked, stop)
		}
	})
	t.Run("allocates the sweep alone", func(t *testing.T) {
		assert.Allocates(t, func() {
			for h := range testHexZero.FieldOfViewSectorSeq(6, RPlus, 3, blocked) {
				sinkHex = h
			}
		}, 1)
	})
	t.Run("slices.AppendSeq allocates the sweep alone with room", func(t *testing.T) {
		buffer := make([]Hex, 0, SectorLen(6, 3))
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHexZero.FieldOfViewSectorSeq(6, RPlus, 3, blocked))
		}, 1)
	})
	t.Run("slices.AppendSeq allocates nothing where nothing can hide", func(t *testing.T) {
		buffer := make([]Hex, 0, SectorLen(6, 3))
		assert.Allocates(t, func() {
			sinkHexes = slices.AppendSeq(buffer, testHexZero.FieldOfViewSectorSeq(6, RPlus, 3, nil))
			sinkHexes = slices.AppendSeq(buffer, testHexZero.FieldOfViewSectorSeq(1, RPlus, 3, blocked))
		}, 0)
	})
}

func TestHex_Equal(t *testing.T) {
	t.Run("same coordinates", func(t *testing.T) {
		assert.True(t, testHex.Equal(Pt(-1, 3)))
	})
	t.Run("one coordinate differs", func(t *testing.T) {
		assert.False(t, testHex.Equal(Pt(-1, 4)))
		assert.False(t, testHex.Equal(Pt(1, 3)))
	})
}

func TestHex_Compare(t *testing.T) {
	t.Run("orders by q first", func(t *testing.T) {
		assert.Equal(t, Pt(1, 9).Compare(Pt(2, 0)), -1)
		assert.Equal(t, Pt(2, 0).Compare(Pt(1, 9)), 1)
	})
	t.Run("falls back to r", func(t *testing.T) {
		assert.Equal(t, Pt(1, 1).Compare(Pt(1, 2)), -1)
		assert.Equal(t, Pt(1, 2).Compare(Pt(1, 1)), 1)
	})
	t.Run("equal", func(t *testing.T) {
		assert.Equal(t, testHex.Compare(testHex), 0)
		assert.Equal(t, testHexZero.Compare(Pt(0, 0)), 0)
	})
	t.Run("antisymmetric and transitive", func(t *testing.T) {
		hexes := Pt(0, 0).Spiral(2)
		for _, a := range hexes {
			for _, b := range hexes {
				assert.Equal(t, a.Compare(b), -b.Compare(a))

				for _, c := range hexes {
					if a.Compare(b) < 0 && b.Compare(c) < 0 {
						assert.Less(t, a.Compare(c), 0)
					}
				}
			}
		}
	})
	t.Run("zero exactly when Equal", func(t *testing.T) {
		for _, h := range testHex.Spiral(2) {
			assert.Equal(t, testHex.Compare(h) == 0, testHex.Equal(h), h.String()+": ")
		}
	})
	t.Run("sorts", func(t *testing.T) {
		hexes := []Hex{Pt(1, 2), Pt(-1, 0), Pt(1, -3), Pt(0, 7)}
		slices.SortFunc(hexes, Hex.Compare)

		assert.Equal(t, hexes, []Hex{Pt(-1, 0), Pt(0, 7), Pt(1, -3), Pt(1, 2)})

		index, found := slices.BinarySearchFunc(hexes, Pt(1, -3), Hex.Compare)
		assert.True(t, found)
		assert.Equal(t, index, 2)
	})
}

func TestHex_IsZero(t *testing.T) {
	t.Run("origin", func(t *testing.T) {
		assert.True(t, testHexZero.IsZero())
	})
	t.Run("any other hex", func(t *testing.T) {
		assert.False(t, testHex.IsZero())
		assert.False(t, Pt(0, 1).IsZero())
		assert.False(t, Pt(1, 0).IsZero())
	})
}

func TestHex_Point(t *testing.T) {
	assert.Equal(t, testHex.Point(), geom.Pt(-1, 3))
}

func TestHex_Vector(t *testing.T) {
	t.Run("q and r", func(t *testing.T) {
		assert.Equal(t, testHex.Vector(), geom.Vec(-1, 3))
	})
	t.Run("moves a point as Add moves the hex", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(2) {
			assert.Equal(t, testHex.Point().Add(h.Vector()), testHex.Add(h).Point(), h.String()+": ")
		}
	})
	t.Run("of a direction's step is its offset", func(t *testing.T) {
		directions := Directions()
		for _, direction := range append(directions[:], DirectionNone) {
			assert.Equal(t, direction.Hex().Vector(), direction.Offset(), direction.String()+": ")
		}
	})
}

func TestHex_Float(t *testing.T) {
	t.Run("same coordinates", func(t *testing.T) {
		hextest.AssertFractionalHex(t, testHex.Float(), FracPt(-1, 3))
	})
	t.Run("round-trips through Round", func(t *testing.T) {
		for _, h := range testHexZero.Spiral(2) {
			hextest.AssertHex(t, h.Float().Round(), h)
		}
	})
}

func TestHex_String(t *testing.T) {
	t.Run("coordinates in parentheses", func(t *testing.T) {
		assert.Equal(t, testHex.String(), "(-1,3)")
		assert.Equal(t, testHexZero.String(), "(0,0)")
	})
	t.Run("widest coordinates", func(t *testing.T) {
		assert.Equal(t, Pt(math.MinInt64, math.MaxInt64).String(), "(-9223372036854775808,9223372036854775807)")
	})
	t.Run("allocates the string alone", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkString = Pt(math.MinInt64, math.MaxInt64).String()
		}, 1)
	})
}

func BenchmarkHex_String(b *testing.B) {
	for b.Loop() {
		sinkString = testHex.String()
	}
}

func TestHex_JSON(t *testing.T) {
	data, err := json.Marshal(testHex)
	assert.NoError(t, err)
	assert.Equal(t, string(data), `{"q":-1,"r":3}`)

	var decoded Hex
	assert.NoError(t, json.Unmarshal(data, &decoded))
	hextest.AssertHex(t, decoded, testHex)
}

func ExamplePt() {
	h := Pt(-1, 3)

	fmt.Println(h)
	fmt.Println(h.QRS())
	// Output:
	// (-1,3)
	// -1 3 -2
}

func ExampleHexFromChunkIndex() {
	fmt.Println(HexFromChunkIndex(5, 2))
	// Output: (-2,2)
}

func ExampleParseHex() {
	h, err := ParseHex("(-1,3)")
	fmt.Println(h, err)

	_, err = ParseHex("(1.5,2)")
	fmt.Println(err != nil)
	// Output:
	// (-1,3) <nil>
	// true
}

func ExampleRangeLen() {
	buffer := make([]Hex, 0, RangeLen(2))
	buffer = slices.AppendSeq(buffer, Pt(0, 0).RangeSeq(2))

	fmt.Println(RangeLen(2), len(buffer), cap(buffer))
	// Output: 19 19 19
}

func ExampleRingLen() {
	fmt.Println(RingLen(0), RingLen(1), RingLen(2))
	// Output: 1 6 12
}

func ExampleSectorLen() {
	fmt.Println(SectorLen(3, 1), SectorLen(3, 2), SectorLen(3, 6))
	// Output: 7 15 36
}

func ExampleHex_Turn() {
	h := Pt(3, 0)

	fmt.Println(h.Turn(1))
	fmt.Println(h.Turn(-1))
	fmt.Println(h.Turn(3))
	// Output:
	// (0,3)
	// (3,-3)
	// (-3,0)
}

func ExampleHex_Chunk() {
	h := Pt(3, 0)
	chunk := h.Chunk(2)
	fmt.Println(chunk, chunk.ChunkCenter(2), h.ChunkLocal(2), h.ChunkIndex(2))
	// Output: (1,0) (5,-2) (-2,2) 5
}

func ExampleHex_ChunkIndex() {
	h := Pt(3, 0)
	fmt.Println(h.ChunkIndex(2), h.ChunkLocal(2).ChunkIndex(2))
	// Output: 5 5
}

func ExampleHex_Neighbor() {
	h := Pt(-1, 3)

	fmt.Println(h.Neighbor(PointyTopEast))
	fmt.Println(h.Neighbor(FlatTopNorth))
	fmt.Println(h.Neighbor(DirectionNone))
	// Output:
	// (0,3)
	// (-1,2)
	// (-1,3)
}

func ExampleHex_DiagonalNeighbors() {
	fmt.Println(Pt(0, 0).DiagonalNeighbors())
	// Output: [(1,1) (-1,2) (-2,1) (-1,-1) (1,-2) (2,-1)]
}

func ExampleHex_Range() {
	fmt.Println(Pt(0, 0).Range(1))
	// Output: [(-1,0) (-1,1) (0,-1) (0,0) (0,1) (1,-1) (1,0)]
}

func ExampleHex_RangeSeq() {
	buffer := make([]Hex, 0, RangeLen(1))
	for _, center := range []Hex{Pt(0, 0), Pt(5, -2)} {
		buffer = slices.AppendSeq(buffer[:0], center.RangeSeq(1))
		fmt.Println(len(buffer), buffer[0])
	}
	// Output:
	// 7 (-1,0)
	// 7 (4,-2)
}

func ExampleHex_Ring() {
	fmt.Println(Pt(0, 0).Ring(1))
	// Output: [(1,0) (0,1) (-1,1) (-1,0) (0,-1) (1,-1)]
}

func ExampleHex_Spiral() {
	fmt.Println(Pt(0, 0).Spiral(1))
	// Output: [(0,0) (0,1) (-1,1) (-1,0) (0,-1) (1,-1) (1,0)]
}

func ExampleHex_SpiralSeq() {
	occupied := []Hex{Pt(2, 0), Pt(0, -1)}

	for h := range Pt(0, 0).SpiralSeq(3) {
		if slices.Contains(occupied, h) {
			fmt.Println("nearest occupied hex:", h)
			break
		}
	}
	// Output: nearest occupied hex: (0,-1)
}

func ExampleHex_Circle() {
	fmt.Println(Pt(0, 0).Circle(math.Sqrt(3)))
	fmt.Println(len(Pt(0, 0).Circle(4)), len(Pt(0, 0).Circle(4.5)))
	// Output:
	// [(-2,1) (-1,-1) (-1,0) (-1,1) (-1,2) (0,-1) (0,0) (0,1) (1,-2) (1,-1) (1,0) (1,1) (2,-1)]
	// 61 73
}

func ExampleHex_Sector() {
	fmt.Println(Pt(0, 0).Sector(2, SMinus, 1))
	fmt.Println(Pt(0, 0).Sector(1, SMinus, 2))
	// Output:
	// [(1,0) (2,-1) (2,0) (1,1)]
	// [(1,-1) (1,0) (0,1)]
}

func ExampleHex_SectorContains() {
	h := Pt(0, 0)

	fmt.Println(h.SectorContains(4, QPlus, 1, Pt(2, -3)))
	fmt.Println(h.SectorContains(4, QPlus, 1, Pt(3, -1)))

	walls := map[Hex]bool{Pt(2, -1): true}
	blocked := func(h Hex) bool {
		return walls[h]
	}

	for _, enemy := range []Hex{Pt(3, 0), Pt(3, -2), Pt(-3, 0)} {
		fmt.Println(enemy, h.SectorContains(5, SMinus, 2, enemy) && h.HasLineOfSight(enemy, blocked))
	}
	// Output:
	// true
	// false
	// (3,0) true
	// (3,-2) false
	// (-3,0) false
}

func ExampleHex_DirectionTo() {
	h := Pt(0, 0)

	fmt.Println(h.DirectionTo(Pt(1, 0)))
	fmt.Println(h.DirectionTo(Pt(3, -1)))
	fmt.Println(h.DirectionTo(Pt(-4, -1)))
	fmt.Println(h.DirectionTo(h))
	// Output:
	// SMinus
	// SMinus
	// SPlus
	// None
}

func ExampleHex_LineTo() {
	fmt.Println(Pt(0, 0).LineTo(Pt(4, -2)))
	// Output: [(0,0) (1,0) (2,-1) (3,-1) (4,-2)]
}

func ExampleHex_LineToSeq() {
	walls := []Hex{Pt(3, -1)}

	for h := range Pt(0, 0).LineToSeq(Pt(4, -2)) {
		if slices.Contains(walls, h) {
			break
		}
		fmt.Println(h)
	}
	// Output:
	// (0,0)
	// (1,0)
	// (2,-1)
}

func ExampleHex_HasLineOfSight() {
	walls := map[Hex]bool{Pt(2, 0): true}
	blocked := func(h Hex) bool {
		return walls[h]
	}

	fmt.Println(Pt(0, 0).HasLineOfSight(Pt(3, 0), blocked))
	fmt.Println(Pt(0, 0).HasLineOfSight(Pt(0, 3), blocked))
	// Output:
	// false
	// true
}

func ExampleHex_FieldOfView() {
	walls := map[Hex]bool{
		Pt(1, -2): true, Pt(2, -2): true, Pt(2, -1): true,
		Pt(-2, 0): true, Pt(-2, 1): true,
		Pt(0, 2): true, Pt(1, 2): true,
		Pt(-1, -2): true,
	}
	blocked := func(h Hex) bool {
		return walls[h]
	}

	visible := Pt(0, 0).FieldOfView(5, blocked)
	fmt.Println(len(visible), "of", RangeLen(5))
	fmt.Println(slices.Contains(visible, Pt(3, 0)), slices.Contains(visible, Pt(3, -2)))
	// Output:
	// 48 of 91
	// true false
}

func ExampleHex_FieldOfViewSector() {
	walls := map[Hex]bool{
		Pt(1, -2): true, Pt(2, -2): true, Pt(2, -1): true,
		Pt(-2, 0): true, Pt(-2, 1): true,
		Pt(0, 2): true, Pt(1, 2): true,
		Pt(-1, -2): true,
	}
	blocked := func(h Hex) bool {
		return walls[h]
	}

	fmt.Println(len(Pt(0, 0).FieldOfViewSector(5, SMinus, 2, blocked)), "of", SectorLen(5, 2))
	fmt.Println(Pt(0, 0).FieldOfViewSector(2, SMinus, 2, blocked))
	// Output:
	// 18 of 35
	// [(1,-1) (1,0) (0,1) (2,-2) (2,-1) (2,0) (1,1) (0,2)]
}

func ExampleHex_Compare() {
	hexes := []Hex{Pt(1, 2), Pt(-1, 0), Pt(1, -3)}
	slices.SortFunc(hexes, Hex.Compare)

	fmt.Println(hexes)
	// Output: [(-1,0) (1,-3) (1,2)]
}

// hexmodOf is hexx's from_hexmod_coordinates, the closed form of an index in [0, RangeLen(radius)).
func hexmodOf(index, radius int) Hex {
	shift := 3*radius + 2
	ms, mcs := (index+radius)/shift, (index+2*radius)/(shift-1)

	return Hex{ms*(radius+1) - mcs*radius, index - ms*(2*radius+1) - mcs*(radius+1)}
}

// circleOf returns the hexes of the range around center that reaches every hex within the
// radius, kept where the square root of their squared distance is at most it, and nil for a
// negative radius.
func circleOf(center Hex, radius float64) []Hex {
	var circle []Hex
	for _, h := range center.Range(int(2*radius/math.Sqrt(3)) + 1) {
		q, r := h.Subtract(center).QR()
		if math.Sqrt(float64(q*q+q*r+r*r)) <= radius {
			circle = append(circle, h)
		}
	}

	return circle
}

// runsThrough reports whether the segment between the centers of source and target passes
// through the inside of hex. It clips the segment against the three bands of cube space the hex
// is the meet of, a formulation that shares nothing with the corner test it checks.
func runsThrough(source, target, hex Hex) bool {
	start, step := source.Subtract(hex), target.Subtract(source)
	startQ, startR, startS := start.QRS()
	stepQ, stepR, stepS := step.QRS()

	enter, leave := 0.0, 1.0
	for _, band := range [3][2]int{{startQ - startR, stepQ - stepR}, {startR - startS, stepR - stepS}, {startS - startQ, stepS - stepQ}} {
		offset, slope := float64(band[0]), float64(band[1])
		if slope == 0 {
			if math.Abs(offset) >= 1 {
				return false
			}
			continue
		}

		enter = max(enter, min((-1-offset)/slope, (1-offset)/slope))
		leave = min(leave, max((-1-offset)/slope, (1-offset)/slope))
	}

	return leave-enter > geom.Delta
}

// everyNth returns the hexes at every stride-th place of the given ones.
func everyNth(hexes []Hex, stride int) []Hex {
	var result []Hex
	for i := stride - 1; i < len(hexes); i += stride {
		result = append(result, hexes[i])
	}

	return result
}

// besideOnRing reports whether the hex has a neighbor on its own ring around source that the
// sector contains.
func besideOnRing(source, hex Hex, radius int, direction Direction, turns int) bool {
	for _, neighbor := range hex.Neighbors() {
		if source.DistanceTo(neighbor) == source.DistanceTo(hex) && source.SectorContains(radius, direction, turns, neighbor) {
			return true
		}
	}

	return false
}

// among returns the predicate holding for the given hexes and no other.
func among(hexes []Hex) func(Hex) bool {
	return func(hex Hex) bool {
		return slices.Contains(hexes, hex)
	}
}

// scattered returns the predicate holding for one hex in modulus, spread over the plane by a
// linear form of the coordinates.
func scattered(modulus int) func(Hex) bool {
	return func(hex Hex) bool {
		return geom.FloorMod(hex.Q*7+hex.R*13, modulus) == 3%modulus
	}
}

// seenAmong returns the given hexes source has a line of sight to past the hexes blocked reports,
// in their order.
func seenAmong(source Hex, hexes []Hex, blocked func(Hex) bool) []Hex {
	var seen []Hex
	for _, h := range hexes {
		if source.HasLineOfSight(h, blocked) {
			seen = append(seen, h)
		}
	}

	return seen
}

// ringsOf returns the hexes within radius of center, ring by ring outward in the order of Ring.
func ringsOf(center Hex, radius int) []Hex {
	var rings []Hex
	for distance := range radius + 1 {
		rings = append(rings, center.Ring(distance)...)
	}

	return rings
}

var (
	sinkHex        Hex
	sinkHexes      []Hex
	sinkBool       bool
	sinkInt        int
	sinkFracHex    FractionalHex
	sinkDirection  Direction
	sinkDirections [6]Direction
	sinkSystems    [7]CoordinateSystem
	sinkPoint      geom.Point[int]
	sinkPoints     [6]geom.Point[int]
	sinkVector     geom.Vector[int]
	sinkVectors    [6]geom.Vector[int]
	sinkString     string

	testHex         = Pt(-1, 3)
	testHexZero     = Pt(0, 0)
	testChunkRadii  = []int{0, 1, 2, 3, 5, 8}
	testCircleRadii = []float64{0, 0.5, 1, 1.5, math.Sqrt(3), 2, 2.5, 3, math.Sqrt(13), 4.5, 6, 6.5, 7, 12.3, 40}
)
