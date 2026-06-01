package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/porridge/calendar-stats/internal/core"
	"github.com/snabb/isoweek"
)

const (
	svgWidth        = 1400
	svgHeight       = 550
	svgMarginLeft   = 55
	svgMarginRight  = 175
	svgMarginTop    = 50
	svgMarginBottom = 60
)

var chartColors = []string{
	"#e74c3c", "#3498db", "#8B4513", "#7f8c8d",
	"#9b59b6", "#27ae60", "#f39c12", "#16a085",
}

func writeSVGChart(outputPath string, ws weeklyStats, categories []*core.Category) error {
	chartW := svgWidth - svgMarginLeft - svgMarginRight
	chartH := svgHeight - svgMarginTop - svgMarginBottom
	n := len(ws.weeks)
	if n == 0 {
		return nil
	}

	type point struct{ x, y float64 }
	type series struct {
		name   string
		color  string
		points []point
	}

	var allSeries []series
	maxVal := 0.0

	for ci, cat := range categories {
		name := string(cat.Name)
		if name == "" {
			name = "uncategorized"
		}
		color := chartColors[ci%len(chartColors)]
		var pts []point
		for i := range ws.weeks {
			avg := catMovingAvg(i, 12, cat.Name, ws)
			if avg > maxVal {
				maxVal = avg
			}
			x := float64(i) / float64(n-1) * float64(chartW)
			pts = append(pts, point{x, avg})
		}
		allSeries = append(allSeries, series{name, color, pts})
	}

	yMax := math.Ceil(maxVal) + 1
	cx, cy := svgMarginLeft, svgMarginTop

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d">`+"\n", svgWidth, svgHeight)
	fmt.Fprintf(&b, `  <rect width="%d" height="%d" fill="white"/>`+"\n", svgWidth, svgHeight)

	// title
	fmt.Fprintf(&b, `  <text x="%d" y="32" text-anchor="middle" font-family="sans-serif" font-size="15" font-weight="bold" fill="#222">Category hours/week (12-week moving average)</text>`+"\n",
		cx+chartW/2)

	// y-axis grid + labels
	ySteps := int(yMax)
	for y := 0; y <= ySteps; y++ {
		yPos := cy + chartH - int(float64(y)/yMax*float64(chartH))
		fmt.Fprintf(&b, `  <line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#e8e8e8" stroke-width="1"/>`+"\n",
			cx, yPos, cx+chartW, yPos)
		fmt.Fprintf(&b, `  <text x="%d" y="%d" text-anchor="end" font-family="sans-serif" font-size="11" fill="#888">%d</text>`+"\n",
			cx-6, yPos+4, y)
	}

	// x-axis labels (every 13 weeks ≈ quarterly)
	for i, wk := range ws.weeks {
		if i%13 == 0 || i == n-1 {
			xPos := cx + int(float64(i)/float64(n-1)*float64(chartW))
			label := isoweek.StartTime(wk.year, wk.week, time.Local).Format("2006-01")
			fmt.Fprintf(&b, `  <line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#aaa" stroke-width="1"/>`+"\n",
				xPos, cy+chartH, xPos, cy+chartH+5)
			fmt.Fprintf(&b, `  <text x="%d" y="%d" text-anchor="middle" font-family="sans-serif" font-size="11" fill="#888">%s</text>`+"\n",
				xPos, cy+chartH+18, label)
		}
	}

	// axes
	fmt.Fprintf(&b, `  <line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#555" stroke-width="1.5"/>`+"\n",
		cx, cy, cx, cy+chartH)
	fmt.Fprintf(&b, `  <line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#555" stroke-width="1.5"/>`+"\n",
		cx, cy+chartH, cx+chartW, cy+chartH)

	// y-axis label
	midY := cy + chartH/2
	fmt.Fprintf(&b, `  <text x="%d" y="%d" text-anchor="middle" font-family="sans-serif" font-size="12" fill="#555" transform="rotate(-90 %d %d)">hours/week</text>`+"\n",
		cx-38, midY, cx-38, midY)

	// data lines
	for _, s := range allSeries {
		var pts []string
		for _, p := range s.points {
			xPos := float64(cx) + p.x
			yPos := float64(cy+chartH) - p.y/yMax*float64(chartH)
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", xPos, yPos))
		}
		fmt.Fprintf(&b, `  <polyline points="%s" fill="none" stroke="%s" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>`+"\n",
			strings.Join(pts, " "), s.color)
	}

	// legend
	legendX := cx + chartW + 20
	legendY := cy + 10
	for i, s := range allSeries {
		yOff := legendY + i*24
		fmt.Fprintf(&b, `  <line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="2.5"/>`+"\n",
			legendX, yOff, legendX+22, yOff, s.color)
		fmt.Fprintf(&b, `  <text x="%d" y="%d" font-family="sans-serif" font-size="13" fill="#333">%s</text>`+"\n",
			legendX+28, yOff+5, s.name)
	}

	fmt.Fprintf(&b, "</svg>\n")

	return os.WriteFile(outputPath, []byte(b.String()), 0644)
}
