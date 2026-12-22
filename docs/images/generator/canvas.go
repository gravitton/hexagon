//lint:file-ignore U1000 the generator of every package shares this file, and none draws with all of it

package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	geom "github.com/gravitton/geometry"
)

const (
	mono      = "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
	sans      = "Helvetica Neue, Helvetica, Arial, sans-serif"
	pageWidth = 960.0
	heroWidth = 936.0
	heroDepth = 292.5
	margin    = 12.0
	gap       = 32.0
	clearance = 12.0
	captionAt = 24.0
	noteAt    = 15.0
	captionPt = 11.0
	notePt    = 10.0
	glyph     = 0.62
)

type point = geom.Point[float64]

type pixel float64

type style struct {
	fill    string
	stroke  string
	width   float64
	dashed  bool
	opacity float64
}

type font struct {
	size   float64
	family string
	anchor string
	halo   bool
}

type span struct {
	text  string
	color string
}

type canvas struct {
	theme   theme
	caption string
	note    string
	body    strings.Builder
	bounds  geom.Box[float64]
	drawn   bool
	view    geom.Box[float64]
}

func newCanvas(t theme, caption string) canvas {
	return canvas{theme: t, caption: caption}
}

func heroArea() geom.Box[float64] {
	return geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(heroWidth, heroDepth))
}

func fade(distance, reach float64) float64 {
	return max(0, 1-distance/reach)
}

func glow(strength float64) float64 {
	return 0.1 + float64(0.9*strength*math.Sqrt(strength))
}

func hundredths(value float64) float64 {
	return math.Round(value*100) / 100
}

func (c *canvas) clip(view geom.Box[float64]) {
	c.bounds, c.drawn, c.view = view, true, view
}

func (c *canvas) cover(at point) {
	if !c.view.IsZero() {
		return
	}

	bounds := geom.Bx(at, at)
	if c.drawn {
		bounds = c.bounds.Union(bounds)
	}
	c.bounds, c.drawn = bounds, true
}

func (c *canvas) width() float64 {
	return max(c.bounds.Width(), c.labelWidth())
}

func (c *canvas) labelWidth() float64 {
	return max(widthOf(c.caption, captionPt), widthOf(c.note, notePt))
}

func (c *canvas) height() float64 {
	return c.bounds.Height()
}

func (c *canvas) polygon(points []point, s style) {
	c.shape("polygon", points, s)
}

func (c *canvas) polyline(points []point, s style) {
	s.fill = "none"
	c.shape("polyline", points, s)
}

func (c *canvas) shape(element string, points []point, s style) {
	coordinates := make([]string, len(points))
	for i, at := range points {
		c.cover(at)
		coordinates[i] = fmt.Sprintf("%s,%s", pixel(at.X), pixel(at.Y))
	}

	fmt.Fprintf(&c.body, `<%s points="%s"%s stroke-linejoin="round"/>`+"\n", element, strings.Join(coordinates, " "), s)
}

func (c *canvas) line(a, b point, s style) {
	c.cover(a)
	c.cover(b)
	fmt.Fprintf(&c.body, `<line x1="%s" y1="%s" x2="%s" y2="%s"%s stroke-linecap="round"/>`+"\n", pixel(a.X), pixel(a.Y), pixel(b.X), pixel(b.Y), s)
}

func (c *canvas) circle(at point, radius float64, s style) {
	c.cover(at.AddXY(-radius, -radius))
	c.cover(at.AddXY(radius, radius))
	fmt.Fprintf(&c.body, `<circle cx="%s" cy="%s" r="%g"%s/>`+"\n", pixel(at.X), pixel(at.Y), radius, s)
}

func (c *canvas) arrow(from, to point, s style) {
	along := to.Subtract(from).Normalize()
	base := to.Add(along.Multiply(-4.5 * s.width))
	side := along.Normal().Multiply(2.25 * s.width)

	c.line(from, base, s)
	c.polygon([]point{to, base.Add(side), base.Add(side.Negate())}, style{fill: s.stroke})
}

func (c *canvas) text(at point, f font, spans ...span) {
	family, anchor := cmp.Or(f.family, mono), cmp.Or(f.anchor, "middle")
	var whole strings.Builder
	for _, s := range spans {
		whole.WriteString(s.text)
	}
	extent := widthOf(whole.String(), f.size)
	switch anchor {
	case "start":
		c.cover(at.AddXY(extent, 0))
	case "end":
		c.cover(at.AddXY(-extent, 0))
	case "middle":
		c.cover(at.AddXY(-extent/2, 0))
		c.cover(at.AddXY(extent/2, 0))
	default:
		panic(fmt.Sprintf("diagrams: unknown text anchor %q", anchor))
	}
	c.cover(at.AddXY(0, -f.size/2))
	c.cover(at.AddXY(0, f.size/2))

	halo := ""
	if f.halo {
		halo = fmt.Sprintf(` stroke="%s" stroke-width="4" stroke-linejoin="round" paint-order="stroke"`, c.theme.cell)
	}
	fmt.Fprintf(&c.body, `<text x="%s" y="%s" font-family="%s" font-size="%g" text-anchor="%s"%s`, pixel(at.X), pixel(at.Y+f.size*0.35), family, f.size, anchor, halo)
	if len(spans) == 1 {
		fmt.Fprintf(&c.body, ` fill="%s">%s</text>`+"\n", spans[0].color, spans[0].text)
		return
	}

	c.body.WriteString(">")
	for _, s := range spans {
		fmt.Fprintf(&c.body, `<tspan fill="%s">%s</tspan>`, s.color, s.text)
	}
	c.body.WriteString("</text>\n")
}

func (c *canvas) content(id int) string {
	if c.view.IsZero() {
		return c.body.String()
	}

	return fmt.Sprintf(`<clipPath id="view-%d"><rect x="%s" y="%s" width="%s" height="%s" rx="6"/></clipPath>`+"\n"+`<g clip-path="url(#view-%d)">`+"\n%s</g>\n",
		id, pixel(c.view.Min.X), pixel(c.view.Min.Y), pixel(c.view.Width()), pixel(c.view.Height()), id, c.body.String())
}

func (p pixel) String() string {
	text := strconv.FormatFloat(float64(p), 'f', 1, 64)
	if text == "-0.0" {
		return "0.0"
	}

	return text
}

func (s style) String() string {
	opacity := ""
	if s.opacity != 0 {
		opacity = fmt.Sprintf(` opacity="%g"`, hundredths(s.opacity))
	}
	fill := cmp.Or(s.fill, "none")
	if s.stroke == "" {
		return fmt.Sprintf(` fill="%s" stroke="none"%s`, fill, opacity)
	}

	dash := ""
	if s.dashed {
		dash = ` stroke-dasharray="5 4"`
	}

	return fmt.Sprintf(` fill="%s" stroke="%s" stroke-width="%g"%s%s`, fill, s.stroke, hundredths(s.width), dash, opacity)
}

func render(t theme, panels []*panel) (string, error) {
	centers, row := centersOf(panels)
	height := 0.0
	captioned, noted := false, false
	for _, p := range panels {
		height = max(height, p.height())
		captioned = captioned || p.caption != ""
		noted = noted || p.note != ""
	}
	if row > pageWidth-margin*2 {
		return "", fmt.Errorf("a row of %.0f px is wider than %.0f px", row, pageWidth-margin*2)
	}

	total := height + margin*2
	if captioned {
		total += captionAt
	}
	if noted {
		total += noteAt
	}

	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f" role="img">`+"\n", pageWidth, total, pageWidth, total)

	for i, p := range panels {
		x := (pageWidth-row)/2 + centers[i]
		left := x - p.bounds.Width()/2 - p.bounds.Min.X
		top := margin + (height-p.height())/2 - p.bounds.Min.Y
		fmt.Fprintf(&svg, `<g transform="translate(%s %s)">`+"\n%s</g>\n", pixel(left), pixel(top), p.content(i))
		if p.caption != "" {
			fmt.Fprintf(&svg, `<text x="%s" y="%s" font-family="%s" font-size="%g" text-anchor="middle" fill="%s">%s</text>`+"\n",
				pixel(x), pixel(margin+height+captionAt-4), mono, captionPt, t.muted, p.caption)
		}
		if p.note != "" {
			fmt.Fprintf(&svg, `<text x="%s" y="%s" font-family="%s" font-size="%g" text-anchor="middle" fill="%s">%s</text>`+"\n",
				pixel(x), pixel(margin+height+captionAt+noteAt-4), sans, notePt, t.muted, p.note)
		}
	}
	svg.WriteString("</svg>\n")

	return svg.String(), nil
}

func centersOf(panels []*panel) ([]float64, float64) {
	widen := 0.0
	for i := 1; i < len(panels); i++ {
		a, b := panels[i-1], panels[i]
		drawn := (a.bounds.Width()+b.bounds.Width())/2 + gap
		labelled := (a.labelWidth()+b.labelWidth())/2 + clearance
		widen = max(widen, labelled-drawn)
	}

	centers := make([]float64, len(panels))
	left, right := -panels[0].width()/2, panels[0].width()/2
	for i := 1; i < len(panels); i++ {
		a, b := panels[i-1], panels[i]
		centers[i] = centers[i-1] + (a.bounds.Width()+b.bounds.Width())/2 + gap + widen
		left = min(left, centers[i]-b.width()/2)
		right = max(right, centers[i]+b.width()/2)
	}
	for i := range centers {
		centers[i] -= left
	}

	return centers, right - left
}

func widthOf(text string, size float64) float64 {
	return float64(len([]rune(text))) * size * glyph
}

func contours(field func(point) float64, area geom.Box[float64], step, level float64) [][]point {
	type corner = geom.Point[int]
	type side struct{ a, b corner }

	columns, rows := int(math.Ceil(area.Width()/step)), int(math.Ceil(area.Height()/step))
	at := func(c corner) point {
		return area.Min.AddXY(float64(float64(c.X)*step), float64(float64(c.Y)*step))
	}
	values := make(map[corner]float64, (columns+1)*(rows+1))
	for y := range rows + 1 {
		for x := range columns + 1 {
			values[geom.Pt(x, y)] = field(at(geom.Pt(x, y)))
		}
	}

	next := map[side][]side{}
	var order []side
	for y := range rows {
		for x := range columns {
			corners := [4]corner{geom.Pt(x, y), geom.Pt(x+1, y), geom.Pt(x+1, y+1), geom.Pt(x, y+1)}
			var crossed []side
			for i, a := range corners {
				b := corners[(i+1)%4]
				if (values[a] < level) == (values[b] < level) {
					continue
				}
				if b.Compare(a) < 0 {
					a, b = b, a
				}
				crossed = append(crossed, side{a, b})
			}
			for i := 0; i < len(crossed); i += 2 {
				a, b := crossed[i], crossed[i+1]
				next[a], next[b] = append(next[a], b), append(next[b], a)
				order = append(order, a, b)
			}
		}
	}

	used := map[side]bool{}
	walk := func(from side) []point {
		var line []point
		for {
			used[from] = true
			line = append(line, at(from.a).Lerp(at(from.b), (level-values[from.a])/(values[from.b]-values[from.a])))
			i := slices.IndexFunc(next[from], func(s side) bool { return !used[s] })
			if i < 0 {
				return line
			}
			from = next[from][i]
		}
	}

	var lines [][]point
	for _, closed := range []bool{false, true} {
		for _, from := range order {
			if used[from] || !closed && len(next[from]) != 1 {
				continue
			}
			line := walk(from)
			if closed {
				line = append(line, line[0])
			}
			lines = append(lines, geom.PolLn(line).Simplify(step/40).Points)
		}
	}

	return lines
}
