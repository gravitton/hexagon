package hex

import (
	"cmp"
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"

	geom "github.com/gravitton/geometry"
)

// Hex is a cell of a hexagonal grid in axial coordinates. The third cube coordinate, s, is -q-r,
// derived and never stored.
type Hex struct {
	Q int `json:"q"`
	R int `json:"r"`
}

// Pt is shorthand for Hex{q, r}.
func Pt(q, r int) Hex {
	return Hex{q, r}
}

// HexFromChunkIndex returns the hex within radius of the origin whose ChunkIndex is index, so it
// undoes ChunkIndex on a hex ChunkLocal returns. An index outside [0, RangeLen(radius)) wraps into
// it. It panics for a negative radius.
func HexFromChunkIndex(index, radius int) Hex {
	if radius < 0 {
		panic(fmt.Errorf("%w %d", ErrNegativeChunkRadius, radius))
	}

	return Hex{0, geom.FloorMod(index, RangeLen(radius))}.ChunkLocal(radius)
}

// ParseHex returns the hex in the form String prints, and an error for any other string. Each
// coordinate is an integer geom.Parse accepts; a fractional one is an error, not rounded.
func ParseHex(s string) (Hex, error) {
	q, r, err := parseCoordinates[int](s, "hex")
	if err != nil {
		return Hex{}, err
	}

	return Hex{q, r}, nil
}

// RangeLen returns the length of Range and Spiral for the radius (1+3r(r+1)), and zero for a
// negative one.
func RangeLen(radius int) int {
	if radius < 0 {
		return 0
	}

	return 1 + 3*radius*(radius+1)
}

// RingLen returns the length of Ring for the radius (6r), one for a zero radius and zero for a
// negative one.
func RingLen(radius int) int {
	if radius < 0 {
		return 0
	}

	return max(6*radius, 1)
}

// SectorLen returns the length of Sector for the radius and the turns (r+t·r(r+1)/2, less ⌈r/2⌉
// for odd t, and 3r(r+1) from six turns on), and zero for a negative radius or negative turns.
func SectorLen(radius, turns int) int {
	if radius < 0 || turns < 0 {
		return 0
	}
	if turns >= 6 {
		return 3 * radius * (radius + 1)
	}

	length := radius + turns*radius*(radius+1)/2
	if turns%2 == 1 {
		return length - (radius+1)/2
	}

	return length
}

// parseCoordinates returns the two coordinates of the form String prints, naming the type of the
// value in its errors.
func parseCoordinates[T geom.Number](s, name string) (T, T, error) {
	coordinates, opened := strings.CutPrefix(s, "(")
	coordinates, closed := strings.CutSuffix(coordinates, ")")
	before, after, separated := strings.Cut(coordinates, ",")
	if !opened || !closed || !separated {
		return 0, 0, fmt.Errorf("hex: invalid %s format %q", name, s)
	}

	q, err := geom.Parse[T](before)
	if err != nil {
		return 0, 0, fmt.Errorf("hex: invalid q value: %w", err)
	}
	r, err := geom.Parse[T](after)
	if err != nil {
		return 0, 0, fmt.Errorf("hex: invalid r value: %w", err)
	}

	return q, r, nil
}

// S returns the third cube coordinate (-q-r).
func (h Hex) S() int {
	return -h.Q - h.R
}

// QR returns Q and R.
func (h Hex) QR() (int, int) {
	return h.Q, h.R
}

// QRS returns Q, R and S.
func (h Hex) QRS() (int, int, int) {
	return h.Q, h.R, h.S()
}

// Length returns the distance from the origin in steps.
func (h Hex) Length() int {
	return max(geom.Abs(h.Q), geom.Abs(h.R), geom.Abs(h.S()))
}

// Add returns the sum of the hexes.
func (h Hex) Add(hex Hex) Hex {
	return Hex{h.Q + hex.Q, h.R + hex.R}
}

// Subtract returns the hex less the given one.
func (h Hex) Subtract(hex Hex) Hex {
	return Hex{h.Q - hex.Q, h.R - hex.R}
}

// Multiply returns the hex with both coordinates multiplied by the factor.
func (h Hex) Multiply(factor int) Hex {
	return Hex{h.Q * factor, h.R * factor}
}

// Lerp returns the hex in which the position interpolated from the hex toward the given one by t
// lies, extrapolated outside [0, 1]. LineTo is nudged off the boundaries between hexes and Lerp is
// not, so on a tie the two can pick different hexes. It panics for a t that is NaN or infinite or
// carries the position past the range of float64.
func (h Hex) Lerp(hex Hex, t float64) Hex {
	return h.Float().Lerp(hex.Float(), t).Round()
}

// Turn returns the hex turned about the origin by steps sixth-turns of increasing angle; negative
// steps go the other way.
func (h Hex) Turn(steps int) Hex {
	switch geom.FloorMod(steps, 6) {
	case 1:
		return Hex{-h.R, -h.S()}
	case 2:
		return Hex{h.S(), h.Q}
	case 3:
		return Hex{-h.Q, -h.R}
	case 4:
		return Hex{h.R, h.S()}
	case 5:
		return Hex{-h.S(), -h.Q}
	default:
		return h
	}
}

// TurnAround returns the hex turned about the pivot by steps sixth-turns of increasing angle;
// negative steps go the other way.
func (h Hex) TurnAround(pivot Hex, steps int) Hex {
	return pivot.Add(h.Subtract(pivot).Turn(steps))
}

// ReflectQ returns the hex reflected across the q-axis, swapping r and s.
func (h Hex) ReflectQ() Hex {
	return Hex{h.Q, h.S()}
}

// ReflectR returns the hex reflected across the r-axis, swapping q and s.
func (h Hex) ReflectR() Hex {
	return Hex{h.S(), h.R}
}

// ReflectS returns the hex reflected across the s-axis, swapping q and r.
func (h Hex) ReflectS() Hex {
	return Hex{h.R, h.Q}
}

// Chunk returns the chunk of radius holding the hex, as a hex of the coarser grid that tiles this
// one with the ranges of radius around the centers ChunkCenter returns. Every hex lies in exactly
// one chunk, and a zero radius returns the hex itself. It panics for a negative radius.
func (h Hex) Chunk(radius int) Hex {
	if radius < 0 {
		panic(fmt.Errorf("%w %d", ErrNegativeChunkRadius, radius))
	}

	area, shift := RangeLen(radius), 3*radius+2
	q, r, s := h.QRS()
	x, y, z := geom.FloorDiv(r+shift*q, area), geom.FloorDiv(s+shift*r, area), geom.FloorDiv(q+shift*s, area)

	return Hex{geom.FloorDiv(1+x-y, 3), geom.FloorDiv(1+y-z, 3)}
}

// ChunkCenter returns the center of the chunk the hex stands for in the coarser grid of radius, as
// a hex of this grid, so Chunk of the result is the hex. The centers are the sums of whole multiples
// of (2r+1, -r) and its sixth-turn, and a zero radius returns the hex itself. It panics for a
// negative radius.
func (h Hex) ChunkCenter(radius int) Hex {
	if radius < 0 {
		panic(fmt.Errorf("%w %d", ErrNegativeChunkRadius, radius))
	}

	q, r, s := h.QRS()

	return Hex{q*(radius+1) - radius*s, r*(radius+1) - radius*q}
}

// ChunkLocal returns the hex relative to the center of its chunk of radius, a hex within radius of
// the origin, so it wraps a hex into the range of a map that wraps around. It panics for a negative
// radius.
func (h Hex) ChunkLocal(radius int) Hex {
	return h.Subtract(h.Chunk(radius).ChunkCenter(radius))
}

// ChunkIndex returns the index of the hex within its chunk of radius, in [0, RangeLen(radius)) and
// zero at the center, every hex of a chunk a different one, so a chunk or a map that wraps around
// stores its hexes in a slice of RangeLen(radius). It is the same for every hex with the same
// ChunkLocal. It panics for a negative radius.
func (h Hex) ChunkIndex(radius int) int {
	if radius < 0 {
		panic(fmt.Errorf("%w %d", ErrNegativeChunkRadius, radius))
	}

	return geom.FloorMod(h.R+(3*radius+2)*h.Q, RangeLen(radius))
}

// Neighbor returns the neighbor in the direction, and the hex itself for DirectionNone.
func (h Hex) Neighbor(direction Direction) Hex {
	return h.Add(direction.Hex())
}

// Neighbors returns the six neighbors in the order of Directions.
func (h Hex) Neighbors() [6]Hex {
	var neighbors [6]Hex
	for i, direction := range Directions() {
		neighbors[i] = h.Neighbor(direction)
	}

	return neighbors
}

// DiagonalNeighbor returns the hex two steps away between the neighbor in the direction and the
// one after it, a twelfth of a turn past the direction, and the hex itself for DirectionNone.
func (h Hex) DiagonalNeighbor(direction Direction) Hex {
	return h.Neighbor(direction).Neighbor(direction.Turn(1))
}

// DiagonalNeighbors returns the six diagonal neighbors in the order of Directions, each a twelfth
// of a turn past the neighbor of the same index.
func (h Hex) DiagonalNeighbors() [6]Hex {
	var neighbors [6]Hex
	for i, direction := range Directions() {
		neighbors[i] = h.DiagonalNeighbor(direction)
	}

	return neighbors
}

// Range returns the hexes within radius of the hex, itself included, in the order of Compare. It
// returns nil for a negative radius.
func (h Hex) Range(radius int) []Hex {
	if radius < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Hex, 0, RangeLen(radius)), h.RangeSeq(radius))
}

// RangeSeq returns an iterator over the hexes of Range, in the same order.
func (h Hex) RangeSeq(radius int) iter.Seq[Hex] {
	return func(yield func(Hex) bool) {
		for q := -radius; q <= radius; q++ {
			for r := max(-radius, -q-radius); r <= min(radius, radius-q); r++ {
				if !yield(Hex{h.Q + q, h.R + r}) {
					return
				}
			}
		}
	}
}

// Ring returns the hexes at exactly distance radius from the hex, by increasing angle from the
// SMinus corner. It returns nil for a negative radius and the hex alone for zero.
func (h Hex) Ring(radius int) []Hex {
	if radius < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Hex, 0, RingLen(radius)), h.RingSeq(radius))
}

// RingSeq returns an iterator over the hexes of Ring, in the same order.
func (h Hex) RingSeq(radius int) iter.Seq[Hex] {
	return func(yield func(Hex) bool) {
		h.ring(radius, 0, yield)
	}
}

// ring yields the hexes at distance radius from the hex by increasing angle, starting first places
// past the SMinus corner, at most radius, and reports whether it yielded them all.
func (h Hex) ring(radius, first int, yield func(Hex) bool) bool {
	if radius < 0 {
		return true
	}
	if radius == 0 {
		return yield(h)
	}

	for _, direction := range Directions() {
		corner := h.Add(direction.Hex().Multiply(radius))
		edge := direction.Turn(2).Hex()

		for j := range radius {
			if !yield(corner.Add(edge.Multiply(first + j))) {
				return false
			}
		}
	}

	return true
}

// Spiral returns the hexes of Range nearest first, each a neighbor of the one before: the hex, then
// ring by ring outward, each ring by increasing angle and ending on its SMinus corner, where Ring
// starts. It returns nil for a negative radius.
func (h Hex) Spiral(radius int) []Hex {
	if radius < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Hex, 0, RangeLen(radius)), h.SpiralSeq(radius))
}

// SpiralSeq returns an iterator over the hexes of Spiral, in the same order.
func (h Hex) SpiralSeq(radius int) iter.Seq[Hex] {
	return func(yield func(Hex) bool) {
		for r := 0; r <= radius; r++ {
			if !h.ring(r, 1, yield) {
				return
			}
		}
	}
}

// Circle returns the hexes whose centers lie within radius of the center of the hex, itself
// included, in the order of Compare. The radius is Euclidean, in the units where neighbors are
// one apart, and a hex is in when the square root of its squared distance, as math.Sqrt rounds
// it, is at most the radius. It returns nil for a negative radius, and panics for a NaN or
// infinite one.
func (h Hex) Circle(radius float64) []Hex {
	limit := circleLimit(radius)
	if limit < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Hex, 0, circleLen(limit)), h.CircleSeq(radius))
}

// CircleSeq returns an iterator over the hexes of Circle, in the same order. It panics for a NaN
// or infinite radius when the walk starts.
func (h Hex) CircleSeq(radius float64) iter.Seq[Hex] {
	return func(yield func(Hex) bool) {
		limit := circleLimit(radius)
		if limit < 0 {
			return
		}

		width := circleWidth(limit)
		for q := -width; q <= width; q++ {
			low, high := circleRows(limit, q)
			for r := low; r <= high; r++ {
				if !yield(Hex{h.Q + q, h.R + r}) {
					return
				}
			}
		}
	}
}

// Sector returns the hexes within radius of the hex and within turns sixth-turns about the
// direction, half of them either side, both borders included, ring by ring outward, by increasing
// angle in each ring. Zero turns is the ray along the direction, and six or more the whole range,
// each ring from the hex opposite the direction. Two sectors of one turn about neighboring
// directions share the hexes on their border. The hex itself is left out, so it returns nil for a
// radius under one, for negative turns and for DirectionNone.
func (h Hex) Sector(radius int, direction Direction, turns int) []Hex {
	if radius < 1 || turns < 0 || direction.IsNone() {
		return nil
	}

	return slices.AppendSeq(make([]Hex, 0, SectorLen(radius, turns)), h.SectorSeq(radius, direction, turns))
}

// SectorSeq returns an iterator over the hexes of Sector, in the same order.
func (h Hex) SectorSeq(radius int, direction Direction, turns int) iter.Seq[Hex] {
	return func(yield func(Hex) bool) {
		if turns < 0 || direction.IsNone() {
			return
		}

		turns = min(turns, 6)
		for ring := 1; ring <= radius; ring++ {
			reach := turns * ring / 2
			start := (6*ring - reach) % (6 * ring)
			side, step := direction.Turn(start/ring), start%ring
			edge := side.Turn(2).Hex()
			hex := h.Add(side.Hex().Multiply(ring)).Add(edge.Multiply(step))

			for range min(2*reach+1, 6*ring) {
				if !yield(hex) {
					return
				}

				hex = hex.Add(edge)
				step++
				if step == ring {
					edge = edge.Turn(1)
					step = 0
				}
			}
		}
	}
}

// SectorContains reports whether the hex is in Sector of the same radius, direction and turns,
// without walking it.
func (h Hex) SectorContains(radius int, direction Direction, turns int, hex Hex) bool {
	ring := h.DistanceTo(hex)
	if ring < 1 || ring > radius || turns < 0 || direction.IsNone() {
		return false
	}

	q, r := hex.Subtract(h).Turn(-int(direction)).QR()
	if r < 0 {
		q, r = q+r, -r
	}

	position := ring - q
	if q == -ring {
		position = 3*ring - r
	}

	return position <= min(turns, 6)*ring/2
}

// circleLimit returns the largest squared distance a hex of Circle may have, q²+qr+r² of its
// offset, and -1 for a negative radius. One below the rounded square of the radius is surely
// within it, so the search only climbs to the rounded square root Circle promises.
func circleLimit(radius float64) int {
	if !geom.IsFinite(radius) {
		panic(geom.ErrNonFinite)
	}
	if radius < 0 {
		return -1
	}

	limit := max(int(radius*radius)-1, 0)
	for math.Sqrt(float64(limit+1)) <= radius {
		limit++
	}

	return limit
}

// circleLen returns the length of Circle for the limit of circleLimit, column by column.
func circleLen(limit int) int {
	length := 0
	width := circleWidth(limit)
	for q := -width; q <= width; q++ {
		low, high := circleRows(limit, q)
		length += max(high-low+1, 0)
	}

	return length
}

// circleWidth returns the largest |q| of a column within the limit, the integer square root of
// 4·limit/3.
func circleWidth(limit int) int {
	return int(math.Sqrt(float64(4 * limit / 3)))
}

// circleRows returns the first and last r of the offsets in column q within the limit, the
// integers with (2r+q)² at most 4·limit-3q², and a first past the last where there are none. The
// square root of an integer this small floors exactly.
func circleRows(limit, q int) (int, int) {
	reach := int(math.Sqrt(float64(4*limit - 3*q*q)))

	return -((q + reach) >> 1), (reach - q) >> 1
}

// DistanceTo returns the distance to the given hex in steps.
func (h Hex) DistanceTo(hex Hex) int {
	return h.Subtract(hex).Length()
}

// DirectionTo returns the direction nearest to the angle toward the given hex, and DirectionNone
// for the hex itself. A hex exactly between two directions takes the earlier of the two by
// increasing angle, the direction DiagonalNeighbor reaches it by.
func (h Hex) DirectionTo(hex Hex) Direction {
	delta := hex.Subtract(h)
	for _, direction := range Directions() {
		q, r, s := delta.Turn(-int(direction)).QRS()
		if q >= r && r > s {
			return direction
		}
	}

	return DirectionNone
}

// LineTo returns the hexes of the straight line from the hex to the given one, one a step, both
// ends included. The line is nudged off the boundaries between hexes, so it never lands on a tie,
// except far enough from the origin that float64 cannot resolve the nudge.
func (h Hex) LineTo(hex Hex) []Hex {
	return slices.AppendSeq(make([]Hex, 0, h.DistanceTo(hex)+1), h.LineToSeq(hex))
}

// LineToSeq returns an iterator over the hexes of LineTo, in the same order.
func (h Hex) LineToSeq(hex Hex) iter.Seq[Hex] {
	return func(yield func(Hex) bool) {
		n := h.DistanceTo(hex)
		for i := 0; i <= n; i++ {
			if !yield(h.lineAt(hex, i, n)) {
				return
			}
		}
	}
}

// HasLineOfSight reports whether the segment between the centers of the hex and target is clear of
// the hexes blocked reports. Neither end counts as a blocker. It differs from LineTo: a hex off the
// line can block the segment, and a hex of the line the segment only touches does not. It asks
// blocked only about the hexes that can block the segment, each at most once, from the hex toward
// target.
func (h Hex) HasLineOfSight(target Hex, blocked func(Hex) bool) bool {
	if blocked == nil {
		return true
	}

	line := h.sightLine(target)

	var previous Hex
	for offset := range line.crossed() {
		switch clearance := line.clearance(offset); {
		case clearance < 0:
			if blocked(h.Add(offset)) {
				return false
			}
		case clearance == 0:
			facing, edge := line.facing(offset)
			if edge && facing != previous && blocked(h.Add(offset)) && blocked(h.Add(facing)) {
				return false
			}
		}

		previous = offset
	}

	return true
}

// FieldOfView returns the hexes of Range(radius) that HasLineOfSight sees past the hexes blocked
// reports, ring by ring outward in the order of Ring. It asks blocked about each hex at most once,
// and returns nil for a negative radius.
func (h Hex) FieldOfView(radius int, blocked func(Hex) bool) []Hex {
	if radius < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Hex, 0, RangeLen(radius)), h.FieldOfViewSeq(radius, blocked))
}

// FieldOfViewSeq returns an iterator over the hexes of FieldOfView, in the same order.
func (h Hex) FieldOfViewSeq(radius int, blocked func(Hex) bool) iter.Seq[Hex] {
	return func(yield func(Hex) bool) {
		if radius < 0 || !yield(h) {
			return
		}

		h.fieldOfView(radius, view{SMinus, 6}, blocked, yield)
	}
}

// FieldOfViewSector returns the hexes of Sector(radius, direction, turns) that HasLineOfSight sees
// past the hexes blocked reports, in that order. It asks blocked only about the hexes that can hide
// one of them, each at most once: those of the sector, and beside an edge a border runs along, the
// hex outside it. It returns nil where Sector does.
func (h Hex) FieldOfViewSector(radius int, direction Direction, turns int, blocked func(Hex) bool) []Hex {
	if radius < 1 || turns < 0 || direction.IsNone() {
		return nil
	}

	return slices.AppendSeq(make([]Hex, 0, SectorLen(radius, turns)), h.FieldOfViewSectorSeq(radius, direction, turns, blocked))
}

// FieldOfViewSectorSeq returns an iterator over the hexes of FieldOfViewSector, in the same order.
func (h Hex) FieldOfViewSectorSeq(radius int, direction Direction, turns int, blocked func(Hex) bool) iter.Seq[Hex] {
	return func(yield func(Hex) bool) {
		if turns < 0 || direction.IsNone() {
			return
		}

		h.fieldOfView(radius, newView(direction, turns), blocked, yield)
	}
}

// fieldOfView yields the hexes of the view within radius, the hex itself left out, that no hex
// blocked reports hides, ring by ring outward.
func (h Hex) fieldOfView(radius int, part view, blocked func(Hex) bool, yield func(Hex) bool) {
	var sweep shadowCast
	if blocked != nil && radius > 1 {
		sweep = newShadowCast(radius)
	}

	for distance := 1; distance < radius; distance++ {
		if !sweep.ring(h, distance, part, blocked, yield) {
			return
		}
	}

	if radius > 0 {
		sweep.ring(h, radius, part, nil, yield)
	}
}

// sightLine returns the segment from the center of the hex to the center of target.
func (h Hex) sightLine(target Hex) sightLine {
	sight := target.Subtract(h)

	return sightLine{sight, sight.width(), sight.edgeStep()}
}

// lineAt returns the hex at step i of the n steps of the line from the hex to target, both nudged
// by the same amount so the line never runs along a hex boundary.
func (h Hex) lineAt(target Hex, i, n int) Hex {
	const nudge = 1e-6

	start := FractionalHex{float64(h.Q) + nudge, float64(h.R) + 2*nudge}
	end := FractionalHex{float64(target.Q) + nudge, float64(target.R) + 2*nudge}

	return start.Lerp(end, float64(i)/float64(max(n, 1))).Round()
}

// width returns how far a hex reaches to either side of the line from the origin through this
// one, in the unit of three times cross: a hex whose center lies nearer the line than that is run
// through, and one exactly that far is touched, at a corner or along an edge.
func (h Hex) width() int {
	q, r, s := h.QRS()

	return max(geom.Abs(q-r), geom.Abs(r-s), geom.Abs(s-q))
}

// edgeStep returns the step from a hex counterclockwise of the line from the origin through this
// one to the hex facing it across the line, where the line runs along the edge the two share, as
// it does toward a diagonal neighbor. It is the zero hex for a line that runs along no edge.
func (h Hex) edgeStep() Hex {
	q, r, s := h.QRS()
	if h.IsZero() || q != r && r != s && s != q {
		return Hex{}
	}

	width := h.width()

	return Hex{(r - s) / width, (s - q) / width}
}

// cross returns the cross product of the hexes as vectors, up to a positive factor: positive
// where the given hex lies counterclockwise of this one, zero where the two are parallel.
func (h Hex) cross(hex Hex) int {
	return h.Q*hex.R - h.R*hex.Q
}

// Equal reports whether the hexes have equal coordinates.
func (h Hex) Equal(hex Hex) bool {
	return h == hex
}

// Compare returns -1, 0 or +1 as the hex sorts before, with or after the given one, by Q and then
// by R.
func (h Hex) Compare(hex Hex) int {
	if c := cmp.Compare(h.Q, hex.Q); c != 0 {
		return c
	}

	return cmp.Compare(h.R, hex.R)
}

// IsZero reports whether the hex is the origin.
func (h Hex) IsZero() bool {
	return h == Hex{}
}

// Point returns Q and R as a point.
func (h Hex) Point() geom.Point[int] {
	return geom.Pt(h.Q, h.R)
}

// Vector returns Q and R as a vector.
func (h Hex) Vector() geom.Vector[int] {
	return geom.Vec(h.Q, h.R)
}

// Float converts the hex to a FractionalHex.
func (h Hex) Float() FractionalHex {
	return FractionalHex{float64(h.Q), float64(h.R)}
}

// String returns the hex as its coordinates: (q,r).
func (h Hex) String() string {
	return h.Point().String()
}
