package main

import (
	geom "github.com/gravitton/geometry"
	hex "github.com/gravitton/hexagon"
)

const (
	heroCell   = 13.5
	heroRadius = 23
)

var heroMap = []string{
	"........................................",
	"..................#....................",
	"........#.........#.....................",
	".......#..........#...............G....",
	".......#................................",
	".......................................",
	".............S............#.............",
	"..........................#............",
	"...........................##...........",
	".................##....................",
	".......#...........#....................",
	"........#..........#...................",
	"........................................",
	".......................................",
}

func hero(t theme) []*panel {
	walls, visible := set(), set()
	var ground []hex.Hex
	var scout, goal hex.Hex
	for y, row := range heroMap {
		for x, tile := range row {
			h := hex.OffsetOddR.From(geom.Pt(x, y))
			ground = append(ground, h)
			switch tile {
			case '#':
				walls[h] = true
			case 'S':
				scout = h
			case 'G':
				goal = h
			}
		}
	}
	for h := range scout.FieldOfViewSeq(heroRadius, contains(walls)) {
		visible[h] = true
	}

	p := newPanel(t, pointyTop, heroCell, "scout.FieldOfView(23, blocked)")
	first, last := p.center(ground[0]), p.center(ground[len(ground)-1])
	p.clip(heroArea().MoveTo(geom.Pt(p.center(ground[len(heroMap[0])-1]).X, last.Y).Midpoint(first)))
	for _, h := range ground {
		distance := scout.DistanceTo(h)
		strength := fade(float64(distance), heroRadius+1)
		switch {
		case h == scout, walls[h]:
			p.tile(h, 0.96, style{fill: t.ink})
		case h == goal:
			p.tile(h, 0.96, style{fill: t.cool})
		case visible[h]:
			opacity := glow(strength)
			if distance%2 == 0 {
				opacity *= 0.62
			}
			p.tile(h, 0.32+float64(0.6*strength), style{fill: t.accent, opacity: opacity})
		default:
			p.tile(h, 0.2, style{fill: t.muted, opacity: 0.35})
		}
	}

	return []*panel{p}
}

func (p *panel) tile(h hex.Hex, scale float64, s style) {
	p.polygon(p.layout.Polygon(h.Point()).Scale(scale).Polygon().Points, s)
}
