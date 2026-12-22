# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project follows [Semantic Versioning](http://semver.org/spec/v2.0.0.html) with one deliberate exception:

**a breaking change may ship in a minor release.** Breaking changes are avoided where the cost is reasonable, but a
Go major version changes the import path for every user, and for a package with a small user base that is often the
more expensive of the two. A breaking change opens its entry with **breaking**, and a release summarized by theme
opens with a **Breaking** group. Renames land as a rename; no deprecated alias is kept.


## [Unreleased](https://github.com/gravitton/hexagon/compare/v1.10.0...main)

## [v1.10.0](https://github.com/gravitton/hexagon/compare/v1.9.2...v1.10.0) (2026-12-22)

### Changed
- **breaking** `Hex.Spiral` and `SpiralSeq` walk one unbroken line, each hex a neighbor of the one before: a ring starts one hex past its `SMinus` corner and ends on it, where it started on the corner and the walk jumped two steps to the next ring. `Ring` and `FieldOfView` keep their order
- Require `geometry` v1.27.0

## [v1.9.2](https://github.com/gravitton/hexagon/compare/v1.9.1...v1.9.2) (2026-12-03)

### Changed
- Require `geometry` v1.24.0

### Fixed
- `HexFromChunkIndex` wraps an index near the ends of an `int`, where the chunk of the hex it built overflowed and gave a hex outside the range

## [v1.9.1](https://github.com/gravitton/hexagon/compare/v1.9.0...v1.9.1) (2026-11-22)

### Changed
- Require `geometry` v1.20.1
- Require `assert` v1.9.0 for the tests

## [v1.9.0](https://github.com/gravitton/hexagon/compare/v1.8.1...v1.9.0) (2026-11-18)

### Added
- `Hex.ChunkIndex` and `HexFromChunkIndex` return the index of a hex within its chunk of a given radius, below `RangeLen` of the radius, and the hex within the radius of the origin that has an index, so a chunk or a wrap-around map stores its hexes in a slice; a negative radius panics with an error wrapping `ErrNegativeChunkRadius`
- `Hex.Chunk`, `ChunkCenter` and `ChunkLocal` return the chunk of a given radius holding a hex, the center of a chunk, and a hex relative to the center of its chunk, for chunked and wrap-around maps, exact in integers; a negative radius panics with an error wrapping `ErrNegativeChunkRadius`
- `Hex.Circle` and `CircleSeq` return the hexes whose centers lie within a Euclidean radius, border included, in the order of `Compare`; a NaN or infinite radius panics

### Changed
- Require `geometry` v1.20.0

## [v1.8.1](https://github.com/gravitton/hexagon/compare/v1.8.0...v1.8.1) (2026-11-18)

### Changed
- Require `geometry` v1.19.0
- `FractionalHex.Round` converts the rounded coordinates without `geom.Cast`, which checked and rounded them again

## [v1.8.0](https://github.com/gravitton/hexagon/compare/v1.7.0...v1.8.0) (2026-11-04)

### Added
- `Hex.SectorContains` reports whether a hex is in a sector without walking it
- `Hex.FieldOfViewSector` and `FieldOfViewSectorSeq` return the hexes of a sector the source sees, sweeping only the cone and asking `blocked` only about hexes that can hide one of it

### Changed
- **breaking** `Hex.Sector`, `SectorSeq` and `SectorLen` take the width of the cone in sixth-turns after the direction: one turn is the former 30° either side, zero the ray along the direction, six or more the whole range around the hex
- Require `geometry` v1.18.0
- CI runs the shared workflow of `gravitton/.github`, with the same steps, and can be started by hand

## [v1.7.0](https://github.com/gravitton/hexagon/compare/v1.6.0...v1.7.0) (2026-11-01)

### Added
- `ErrUnknownCoordinateSystem` – the sentinel a panic of a coordinate system outside the seven matches with `errors.Is`
- `Direction.TurnsTo` returns the fewest sixth-turns from one direction to another, the inverse of `Turn`
- `Hex.Sector` and `SectorSeq` return the cone of hexes within a radius and 30° either side of a direction, and `SectorLen` their number

### Changed
- **breaking** The panic value of a coordinate system outside the seven is an `error` rather than a string; a `recover` that asserted a string must assert an `error`
- **breaking** `Hex.FieldOfViewRange` and `FieldOfViewRangeSeq` are renamed `FieldOfView` and `FieldOfViewSeq`
- **breaking** `Hex.HasLineOfSightFunc` is renamed `HasLineOfSight`
- **breaking** `Hex.Line` and `LineSeq` are renamed `LineTo` and `LineToSeq`
- Require `assert` v1.7.0 for the tests

### Removed
- **breaking** `Hex.HasLineOfSight` taking a `[]Hex` of blockers is removed: the sight methods take `blocked func(Hex) bool`, as `slices.Contains` in a closure on a short list or a lookup in a map on a larger one
- **breaking** `Hex.FieldOfView`, `FieldOfViewSeq`, `FieldOfViewFunc` and `FieldOfViewFuncSeq` over given candidates are removed: filter them by `HasLineOfSight`
- **breaking** `Hex.To` is removed: use `CoordinateSystem.To`

### Fixed
- `Hex.Length` and `DistanceTo` no longer go negative from a distance of 2^62, where the sum of the cube coordinates overflowed
- `FractionalHex.Length` and `DistanceTo` take the largest cube coordinate, without the rounding error a sum picks up, so `FracPt(1.4, -1.8).Length()` is exactly `1.8`
- `Hex.SpiralSeq` yields hexes for the largest radius, where it yielded none, so a nearest-first search needs no bound

## [v1.6.0](https://github.com/gravitton/hexagon/compare/v1.5.0...v1.6.0) (2026-10-15)

### Added
- `CoordinateSystem.Neighbors` returns the six cells beside an index in the order of `Directions`, as an array
- `DirectionOffsets` returns the `Offset` of each direction in the order of `Directions`
- `Hex.Vector` and `FractionalHex.Vector` return `Q` and `R` as a `geom.Vector`
- `FractionalHex.IsFinite` reports whether both coordinates are numbers, neither NaN nor infinite: the test for a fractional hex `Round` takes to a hex without panicking
- `Hex.FieldOfViewRange` and `FieldOfViewRangeSeq` return the hexes within a radius visible past the hexes a function reports as blocking, in the order of `Spiral`: the field `FieldOfViewFunc` gives for the spiral, found in one sweep outwards that asks about each hex at most once, about fifteen times faster at a radius of 40

### Changed
- `FractionalHex.Round` rounds each coordinate with `geom.RoundHalfUp`, a tie toward positive infinity, where `math.Round` took it away from zero: a point on an edge goes to the same side on every hex, where a hex at the origin lost the edges its neighbours on either side both claimed
- The `hextest` helpers take `hextest.Testing`, declared in the package with the `Helper` and `Errorf` methods they call, rather than `assert.Testing`, so no signature names the assertion library; a `*testing.T` and any `assert.Testing` still pass as they are
- `FieldOfView` and `FieldOfViewFunc` return `nil` for no candidates, where they returned an empty slice
- `HasLineOfSightFunc` and the `FieldOfViewFunc` forms ask `blocked` only about a hex that can block, each at most once: no longer about the source, the target or a hex the segment only touches at a corner, and once rather than twice about the two hexes beside an edge the segment runs along
- `Hex.String` and `FractionalHex.String` print through the `geom.Point` of their coordinates rather than `fmt.Sprintf`, so each allocates the string it returns and nothing else; the text printed is unchanged
- `HasLineOfSightFunc` and the `FieldOfViewFunc` forms walk the sight line without dividing, about a fifth faster on a long line
- Requires `geometry` v1.17.0, up from v1.15.0
- CI scans for fused multiply-adds on arm64 and amd64 v3 against `.github/fused.txt` and measures coverage in the test step

### Removed
- **breaking** `Hex.RangeIntersection`, `AppendRangeIntersection` and `RangeIntersectionSeq` are removed: filter `RangeSeq` by `DistanceTo` the other center, or intersect two regions in `grid`
- **breaking** `Hex.AppendRange`, `AppendRing`, `AppendSpiral`, `AppendLine`, `AppendFieldOfView` and `AppendFieldOfViewFunc` are removed: `slices.AppendSeq(dst, h.RangeSeq(radius))` on the `Seq` form of each appends the same hexes into a reused buffer and allocates nothing once it has room

### Fixed
- `FractionalHex.Multiply` rounds each product before returning it, so a sum it feeds gives the same bits on every architecture


## [v1.5.0](https://github.com/gravitton/hexagon/compare/v1.4.0...v1.5.0) (2026-10-04)

The package now follows `geometry` v1.15.0 convention for convention: enums have a `None` member, parse and marshal
as text, and a count of steps is a `Turn`. Every traversal comes in three forms sharing one walk, a slice, an `Append`
onto a reused buffer and an `iter.Seq`, and line of sight tests the exact segment in integers rather than the hexes of
`Line`.

### Added
- `DirectionNone` and `Direction.IsNone` – the absence of a direction, matching `geom.Direction`: it steps nowhere (`Offset` and `Hex` give a zero step, `Hex.Neighbor` returns the hex itself, `CoordinateSystem.Offset` gives the zero vector), turns to itself and has no angle
- `Direction.Angle` – the angle of a direction in `[0, 2π)`, in the order of the constants, and NaN for `DirectionNone`
- `DirectionFromAngle(angle)` – the direction nearest to an angle, `DirectionNone` for NaN and ±Inf, round-tripping with `Angle` for every direction
- `ParseDirection(name)`, `Direction.MarshalText` and `UnmarshalText` – a direction is stored as `"QPlus"` in JSON and as a map key rather than as its number, like `geom.Direction`; `"None"` parses to `DirectionNone`
- `CoordinateSystemNone`, `CoordinateSystem.IsNone`, `ParseCoordinateSystem`, `MarshalText` and `UnmarshalText` – the same for the seven systems, like `geom.Orientation`
- `CoordinateSystems()` – all seven systems in order, as a fresh array
- `ParseHex(s)` and `ParseFractionalHex(s)` – read back the `(q,r)` form `String` prints, as `geom.ParsePoint` does, with errors naming the coordinate that failed and wrapping the `strconv` error
- `Hex.AppendRange`, `AppendRing`, `AppendSpiral`, `AppendLine` and `AppendFieldOfView` – the `Append` form of every slice result, appending to a buffer the caller reuses as `strconv.AppendInt` does, so a loop allocates nothing once the buffer has room; the slice methods are the `Append` form on a buffer of the exact size
- `Hex.Equal` and `FractionalHex.Equal` – exact for `Hex`, within `geom.Epsilon` for `FractionalHex`
- `Hex.Lerp(hex, t)` – the hex at the interpolated position, rounded through `FractionalHex`
- `Hex.Float` – the `FractionalHex` of a hex, the counterpart of `FractionalHex.Round`
- `FractionalHex.Length`, `DistanceTo`, `Add`, `Subtract`, `Multiply` and `IsZero` – the arithmetic `Hex` has, without rounding to a hex
- `FractionalHex.Turn`, `TurnAround`, `ReflectQ`, `ReflectR` and `ReflectS` – the cube-space geometry `Hex` has, for a sub-hex position; a turn permutes and negates the cube coordinates directly, so it carries one rounding at most however many steps it takes
- `Hex.RangeSeq`, `RingSeq`, `SpiralSeq`, `LineSeq` and `FieldOfViewSeq` – the traversals as `iter.Seq[Hex]`, named like `strings.SplitSeq`, walking the hexes of the slice method in the same order without a buffer and stopping when the loop breaks; the `Append` forms range over them, so the three forms of a traversal share one walk
- `RangeLen(n)` and `RingLen(radius)` – the number of hexes within a radius and at exactly a radius, the lengths of `Range`, `Spiral` and `Ring`, for sizing the buffer their `Append` forms fill, named as `base64.EncodedLen` is
- `Hex.RangeIntersection(n, other, m)`, `AppendRangeIntersection` and `RangeIntersectionSeq` – the hexes two ranges share, read off the cube bounds without building either range
- `Hex.HasLineOfSightFunc(target, blocked)`, `FieldOfViewFunc`, `AppendFieldOfViewFunc` and `FieldOfViewFuncSeq` – sight by the rule of `HasLineOfSight` for a `blocked func(Hex) bool`, named as `slices.ContainsFunc` is: they ask it only about the hexes the segment meets, walking them in integers from the source, so they cost the distance however many hexes block, where the slice forms cost a pass over the blockers; faster on a large or dense map, slower on a small or sparse one
- `Hex.DiagonalNeighbor(direction)` and `DiagonalNeighbors()` – the six hexes two steps away that lie between two neighbors, each named by the direction it follows by a twelfth of a turn, so no second enum is needed
- `Hex.DirectionTo(target)` – the direction of a neighbor, or the nearest one for a distant hex, compared in cube coordinates so it is exact at any distance; a target exactly on a diagonal takes the direction of lower angle, and the hex itself gives `DirectionNone`
- `CoordinateSystem.Neighbor(index, direction)` – the coordinate beside an index in any of the seven systems, the step every offset-system caller wrote as `index.Add(system.Offset(index, direction))`
- Runnable examples on pkg.go.dev for the constructors, `Turn`, `Neighbor`, `Range`, `Ring`, `Spiral`, `Line`, line of sight, `Compare`, the coordinate conversions, `DirectionFromAngle` and `FractionalHex.Round`
- Fuzz tests for `ParseHex`, `Hex.Line`, `FractionalHex.Round`, `DirectionFromAngle` and the `CoordinateSystem` round-trip, whose seeds run with every `go test`
- Benchmarks for the `Append` forms, `Hex.Lerp`, `Turn`, `DistanceTo`, `ParseHex`, `FractionalHex.Lerp` and `Turn`, `DirectionFromAngle` and `CoordinateSystem.Offsets`, `To` and `From`
- Tests pinning that `Directions`, `CoordinateSystems`, `CoordinateSystem.Offsets`, `Offset`, `To` and `From`, `Hex.Lerp` and `FractionalHex.Round` allocate nothing, and property tests tying `Turn`, the reflections, `Ring`, `Range`, `DistanceTo`, `FieldOfView` and the offset tables to one another

### Changed
- **breaking** `Direction.Rotate`, `Hex.Rotate` and `Hex.RotateAround` are `Turn` and `TurnAround`, following `geom.Direction.Turn`: a count of steps is a turn, and `Rotate` is kept for an angle in radians
- **breaking** `Directions` is the function `Directions()` returning a fresh array, matching `geom.Directions()`, so a caller cannot alter the package's own list
- **breaking** `Direction(-1)` is `DirectionNone` rather than `QPlus`; every other out-of-range value still wraps into `[SMinus, QPlus]`
- **breaking** `CoordinateSystem.String` prints `"None"` for a value outside the seven, where it printed `CoordinateSystem(99)`
- **breaking** `Hex.Neighbors` returns a `[6]Hex` array rather than a slice, so it allocates nothing
- **breaking** `Hex` and `FractionalHex` have JSON tags, so a hex is stored as `{"q":1,"r":-2}` with the one-character keys `geom` uses
- **breaking** The assertions moved to the new `hextest` package as `hextest.AssertHex` and `hextest.AssertFractionalHex`, so the main package no longer imports a test library itself. They take the expected value rather than loose `q, r` coordinates, take `assert.Testing` rather than `*testing.T`, return whether the assertion held and prefix their messages per field, like every `geomtest.Assert*` helper. `AssertFracHex` is renamed `AssertFractionalHex` and compares through `geomtest.AssertNumber`, within `geom.EpsilonRelative`, so the tolerance holds at any magnitude
- **breaking** `Hex.HasLineOfSight`, and `FieldOfView` through it, test the exact segment between the two hex centers in integers, where they walked the hexes of `Line`: a blocker the segment clips at a corner now blocks though it is off the `Line`, a hex the segment only touches at a corner no longer blocks, and where the segment runs along the edge between two hexes, as towards a diagonal neighbor, both of them must block. This is the visibility symmetric shadow casting computes; it costs one pass over the blockers per target whatever the distance, and no float is involved
- **breaking** `FractionalHex.Round`, and `Hex.Lerp` through it, convert through `geom.Cast` and so panic for a NaN or infinite coordinate, where they returned a platform-dependent hex
- Require `geometry` v1.15.0 and `assert` v1.6.0
- `Hex.Spiral` allocates once rather than once per ring, and `HasLineOfSight` builds nothing, so a line-of-sight test allocates nothing and `FieldOfView` allocates only its result
- `Hex.Neighbor` steps by `Direction.Hex`, so a direction has one lattice step and the two cannot disagree
- `CoordinateSystem` outside the seven panics with `hex: unknown coordinate system` and the value, as `geom` panics on an unknown `Orientation`
- `Direction.Angle`, `DirectionFromAngle` and the README direction table state that their angles are those of a pointy-top layout, which a flat-top layout turns by π/6
- `DoubleWidth` and `DoubleHeight` state that they address only cells whose column and row share a parity, and that `From` maps any other coordinate to a cell beside it
- The conventions moved from the README into the package documentation, the spec on pkg.go.dev
- The README no longer lists planned features

### Fixed
- `FractionalHex.String` formats through `geom.String`, as `geom.Point.String` does, so a coordinate that rounds to zero prints `0.00` rather than `-0.00`
- `FractionalHex.Lerp`, and through it `Hex.Lerp` and `Hex.Line`, give the same bits on every architecture: `geom.Lerp` in geometry v1.15.0 rounds its product before adding it, so arm64 and amd64 v3 no longer fuse it into a multiply-add, which could pick a different hex there
- `Direction.Turn` no longer overflows for a step count or a direction value near the limits of `int`
- `CoordinateSystem.Offset` panics for a system outside the seven with `DirectionNone` too, where it returned the zero vector
- `DoubleWidth.From` and `DoubleHeight.From` floor a coordinate of mixed parity, so it lands on the side of lower q or r at every position, where it rounded toward the origin

### Removed
- The indirect `github.com/gravitton/x` dependency, which geometry v1.15.0 dropped


## [v1.4.0](https://github.com/gravitton/hexagon/compare/v1.3.0...v1.4.0) (2026-08-26)

### Added
- `Hex.Compare(hex) int` – orders hexes by Q and then by R in the `cmp.Compare` convention, the axial counterpart of `geom.Point.Compare`, for `slices.SortFunc` and `slices.BinarySearchFunc`. The order is total but arbitrary in space — it follows neither distance nor angle from the origin


## [v1.3.0](https://github.com/gravitton/hexagon/compare/v1.2.0...v1.3.0) (2026-08-26)

### Changed
- Require Go 1.27
- **breaking** `Direction` constants are renumbered to run by increasing angle — `SMinus`, `RPlus`, `QMinus`, `SPlus`, `RMinus`, `QPlus` — matching `geometry` v1.11.0, so a positive `Rotate` step is counterclockwise in math coordinates and clockwise as drawn on a screen with Y pointing down. Everything ordered by direction follows the new order: `Directions`, the offset tables, `CoordinateSystem.Offsets`, `Hex.Neighbors`, `Hex.Ring`, and `Hex.Spiral`
- `Hex.Rotate` and `Hex.RotateAround` now turn in the same sense as `Direction.Rotate`, as they always did before the reorder — no change for callers, but the two are now guaranteed consistent and tested as such
- **breaking** `Hex.Ring` starts from the `SMinus` corner (angle 0) instead of the `QMinus` corner, making `Ring(1)` exactly `Neighbors()`; `Hex.Spiral` follows
- **breaking** `Direction.NeighborOffset()` renamed to `Direction.Offset()`, matching `geom.Direction.Offset` and freeing the name from the package-level `NeighborOffset` function
- **breaking** Compass direction aliases spelled out in full, matching `geometry`: `FlatTopSE` is now `FlatTopSouthEast`, `PointyTopNE` is now `PointyTopNorthEast`, and so on for all twelve
- **breaking** `To(hex, system)` and `From(index, system)` replaced by the methods `CoordinateSystem.To(hex)` and `CoordinateSystem.From(index)`; `Hex.To(system)` is unchanged and now forwards to `system.To(hex)`
- **breaking** `NeighborOffsets(index, system)` and `NeighborOffset(index, system, direction)` replaced by the methods `CoordinateSystem.Offsets(index)` and `CoordinateSystem.Offset(index, direction)`, matching the method style `geometry` v1.10.0 moved to
- **breaking** `NeighborOffsetsAxial`, `NeighborOffsetsOffsetOddR`, `NeighborOffsetsOffsetEvenR`, `NeighborOffsetsOffsetOddQ`, `NeighborOffsetsOffsetEvenQ`, `NeighborOffsetsDoubleWidth`, and `NeighborOffsetsDoubleHeight` removed — `CoordinateSystem.Offsets` covers all seven
- **breaking** `DirectionsOffsetOddR`, `DirectionsOffsetEvenR`, `DirectionsOffsetOddQ`, `DirectionsOffsetEvenQ`, `DirectionsDoubleWidth`, and `DirectionsDoubleHeight` unexported, now reached through `CoordinateSystem.Offsets`
- **breaking** `ToAxial`, `ToOffsetOddR`, `ToOffsetEvenR`, `ToOffsetOddQ`, `ToOffsetEvenQ`, `ToDoubleWidth`, `ToDoubleHeight` and their seven `From` counterparts unexported; `CoordinateSystem.To` and `CoordinateSystem.From` are the entry points
- **breaking** `Directions` now lists the six `Direction` values rather than their offset vectors, matching `geom.Directions`; the vectors moved to the unexported `directionOffsets`, reachable via `Direction.Offset`
- `mod6` replaced by `geom.Mod` from `geometry` v1.10.0

### Added
- `Direction.Hex() Hex` — the unit hex step in a direction, the `Hex` counterpart of `Direction.Offset`

### Fixed
- `Direction.Offset`, `Hex.Neighbor`, and `Direction.String` no longer panic or misreport for negative directions — all direction inputs now wrap into `[SMinus, QPlus]`
- `CoordinateSystem.Offset` wraps out-of-range directions instead of panicking, as the old `NeighborOffset` free function did not
- `Hex.HasLineOfSight` no longer treats the source hex as a blocker, as the documentation already promised
- `Hex.Length` computes `(|q|+|r|+|s|)/2` in integer arithmetic instead of round-tripping through `float64`
- Neighbor offsets are returned as `[6]ints.Vector` by value; the removed functions returned slices aliasing the package's own tables, so callers could mutate them


## [v1.2.0](https://github.com/gravitton/hexagon/compare/v1.1.0...v1.2.0) (2026-05-03)

### Added
- `Hex.IsZero() bool` — reports whether the hex equals the zero value `{0, 0}`
- `CoordinateSystem.String() string` — human-readable name for each coordinate system constant
- `Direction.String() string` — human-readable name for each direction constant
- Named direction aliases for flat-top grids: `FlatTopSE`, `FlatTopNE`, `FlatTopN`, `FlatTopNW`, `FlatTopSW`, `FlatTopS`
- Named direction aliases for pointy-top grids: `PointyTopE`, `PointyTopNE`, `PointyTopNW`, `PointyTopW`, `PointyTopSW`, `PointyTopSE`

### Changed
- **breaking** `H(q, r int)` constructor renamed to `Pt(q, r int)`
- **breaking** `F(q, r float64)` constructor renamed to `FracPt(q, r float64)`

### Removed
- **breaking** `Layout` type removed from the package (moved to [`gravitton/grid`](https://github.com/gravitton/grid))


## [v1.1.0](https://github.com/gravitton/hexagon/compare/v1.0.0...v1.1.0) (2026-04-25)

### Added
- `Hex.Ring(radius)` — hexes at exactly the given distance from a center hex, ordered counterclockwise
- `Hex.Spiral(radius)` — all hexes from center outward to radius, ring by ring (nearest-first traversal)
- `Hex.Rotate(steps)` — rotate a hex around the origin by `steps×60°` (clockwise on screen; negative = counterclockwise)
- `Hex.RotateAround(center, steps)` — same as `Rotate` but around an arbitrary center hex
- `Hex.ReflectQ()`, `Hex.ReflectR()`, `Hex.ReflectS()` — mirror a hex across the q-, r-, or s-axis in cube space
- `Direction.Opposite()` — returns the direction directly opposite (3 steps away)
- `Direction.Rotate(steps)` — advances a direction by `steps` positions, with wrap-around and negative support


## [v1.0.0](https://github.com/gravitton/hexagon/commits/v1.0.0) (2025-10-27)

### Added
- Support for multiple hex coordinate systems
- Support direction offsets
- Support for multiple hex grid layouts that maps hexes to pixels (and back)
