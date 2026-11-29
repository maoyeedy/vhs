package main

import (
	"strings"
	"testing"
)

func TestRenderTextSegmentIsolatesNonASCIISymbols(t *testing.T) {
	gen := &SVGGenerator{
		options: SVGConfig{
			FontSize: 32,
		},
		fontSize:  32,
		charWidth: 20, // intentional mismatch with 32*0.6=19.2 to prove cellAdvance uses fontSize
		textClass: "t",
	}

	cases := []struct {
		name string
		text string
		want string
	}{
		{
			name: "ascii and box drawing stay single chunk",
			text: "\u2500\u2500\u2502abc",
			want: `<tspan class="t">──│abc</tspan>`,
		},
		{
			name: "star isolated with grid x and following run re-anchored",
			text: "1.4k \u2605  yasirkula/",
			want: `<tspan class="t">1.4k </tspan><tspan x="96" class="t">★</tspan><tspan x="115.2" class="t">  yasirkula/</tspan>`,
		},
		{
			name: "adjacent isolated symbols each get own chunk",
			text: "a\u2605\u2605b",
			want: `<tspan x="0" class="t">a</tspan><tspan x="19.2" class="t">★</tspan><tspan x="38.4" class="t">★</tspan><tspan x="57.6" class="t">b</tspan>`,
		},
		{
			name: "leading isolated symbol anchors at 0 and re-anchors next run",
			text: "\u25b8 Lists",
			want: `<tspan x="0" class="t">▸</tspan><tspan x="19.2" class="t"> Lists</tspan>`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var sb strings.Builder
			gen.renderTextSegment(&sb, tc.text, 0, 0, len([]rune(tc.text)), false, nil)
			if got := sb.String(); got != tc.want {
				t.Fatalf("got:\n  %s\nwant:\n  %s", got, tc.want)
			}
		})
	}
}
