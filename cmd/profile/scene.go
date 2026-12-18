package main

import (
	"fmt"
	"strings"
	"time"
)

// Pixel sprites. # is the outline, t the coat, s the markings.

const maine = `
.....................#.........#..
.....................##.......##..
..####...............#t#.....#t#..
.#ttts#..............#pt#####tp#..
#ttssst#............#tptstststpt#.
#tstttt#............#tttstststtt#.
#stttss#...........#sstttttttttss#
.#ttsss#..........#ttt##ttttt##tt#
.#tsttt###########ttssttwtttwwtss#
..#tttttstttstttsttttwwwwpwwwwwt#.
...#ssstssttssttsssttttwwwwwwwt#..
....#ttttstttstttsttttwwwwwwwwtt#.
.....#tstttttttttttstttwwwwwwtt#..
.....#tsstttsttttttsstttwwwwtt#...
.....#tttttttwwwwttttstttwwttt#...`
const walk = maine + `
.....#ttttwwwwwwwwwwtttttttt#.....
.....#ttt#############tttt##......
....#ttt#.............#ttt#.......
...#www#..............#www#.......
...####...............####........
`
const stride = maine + `
......#ttttwwwwwwwwwttttttt#......
.......#ttt#########tttt###.......
........#ttt#......#ttt#..........
.........#www#....#www#...........
.........####.....####............
`
const sit = `
....#...........#....
...#s#.........#s#...
...#ss#########ss#...
...#sptttttttttps#...
..#tssssttwttsssst#..
..#tssssswwwssssst#..
..#ss#bsswwwssb#ss#..
..#ssbbwwwwwwwbbss#..
..#tswwwwwpwwwwwst#..
...#wwwwwwwwwwwww#...
..#ttwwwwwwwwwwwtt#..
...#ttwwwwwwwwwtt#...
..#ttwwwwwwwwwwwtt#..
..#sttwwwwwwwwwtts#..
.#sstttwwwwwwwtttss#.
.#ssttwwwwwwwwwttss#.
.#ttttwwwwwwwwwtttt#.
..#ttwwww#wwwwwttt#..
...#wwwww#wwwwwww#...
....#############....
`
const nap = `
.....................#........#.....
....................#t#......#s#....
.........########..#tpt######sps#...
.......##tttsssss###tptttwwwssps#...
......#ttttttsssss#tttttwwwwwssss#..
...###tttttwwwwww#tttttwwwwwwwssss#.
..#sssttttwwwwwww#tt###wwwwww###ss#.
.#sssstttwwwwwwww#wwwwwwwpwwwwwwww#.
.#ssstttwwwwwwwwww#wwwwwwwwwwwwww#..
#ttttt##########w#wwwwwwwwwwwwwwww#.
.#ttssstttwwwwww##wwwwwwwwwwwwwww#..
#tttssssttttwwwwwt##wwwww##wwwww#...
.##tttssstttttwwwwww############....
...###################..............
`

func sprite(grid, coat, spot string) string {
	var out strings.Builder
	for _, p := range []struct {
		key   rune
		color string
	}{{'#', "#202039"}, {'t', coat}, {'s', spot}, {'p', "#ed8582"}, {'w', "#fff8ee"}, {'b', "#57c8ff"}} {
		if !strings.ContainsRune(grid, p.key) {
			continue
		}
		fmt.Fprintf(&out, `<path fill="%s" d="`, p.color)
		for y, row := range strings.Split(strings.TrimSpace(grid), "\n") {
			for x, v := range row {
				if v == p.key {
					fmt.Fprintf(&out, "M%d %dh1v1h-1z", x, y)
				}
			}
		}
		out.WriteString(`"/>`)
	}
	return out.String()
}
func draw(c Calendar, night bool) string {
	var out strings.Builder
	f := func(s string, a ...any) { fmt.Fprintf(&out, s, a...) }
	sky, low, cloud, hill, trees, ground, ink, orb := "#93d1ea", "#ffe6c1", "#fff8e8", "#96babc", "#527e83", "#315b5c", "#effff7", "#fffbd7"
	tiles := []string{"#47716e", "#87b49a", "#bada93", "#e6ed9b", "#ffce78"}
	if night {
		sky, low, cloud, hill, trees, ground, ink, orb = "#18204c", "#b481a8", "#887bab", "#625b8a", "#333861", "#151b36", "#d6e8ff", "#fff1bd"
		tiles = []string{"#273455", "#326187", "#4498ac", "#80d8c4", "#ffe599"}
	}
	f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 275" role="img" aria-labelledby="title">
<title id="title">%d contributions · 红虎斑缅因、蓝双色布偶和长毛三花</title>
<defs>
 <linearGradient id="sky" x2="0" y2="1"><stop stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>
 <clipPath id="round"><rect width="900" height="275" rx="14"/></clipPath>
 <path id="cloud" d="M0 0v-4h10v-5h9v-6h16v6h9v5h14v4Z"/>
 <path id="pine" d="M0 0v-6h6v-5H3v-4h5v-5H6v-4h5v-5h3v5h5v4h-2v5h5v4h-3v5h6v6Z"/>
</defs>
<style>
@keyframes stroll{0%%,10%%{transform:translateX(0)}39%%,50%%{transform:translateX(156px)}89%%,100%%{transform:translateX(0)}}
@keyframes turn{0%%,44%%{transform:translateX(0) scaleX(1)}45%%,93%%{transform:translateX(102px) scaleX(-1)}94%%,100%%{transform:translateX(0) scaleX(1)}}
@keyframes stride{0%%{opacity:1}50%%{opacity:0}}
.stand{animation:stride .55s steps(1) infinite}.stride{opacity:0;animation:stride .55s steps(1) -.275s infinite;animation-fill-mode:both}
@keyframes bounce{50%%{transform:translateY(-3px)}}
@keyframes breath{50%%{transform:scaleY(.92)}}
@keyframes float{0%%{opacity:0;transform:translate(0,0)}25%%{opacity:1}100%%{opacity:0;transform:translate(12px,-20px)}}
@keyframes swish{50%%{transform:rotate(-18deg)}}
@keyframes drift{to{transform:translateX(45px)}}
@keyframes glint{50%%{opacity:.23}}
.patrol{animation:stroll 23s steps(52) infinite}.turn{animation:turn 23s steps(1) infinite}.bounce{animation:bounce .55s steps(2) infinite}
.breathe{animation:breath 3.6s steps(3) infinite;transform-origin:0 42px}.sleep{animation:float 3.6s steps(12) infinite}
.tail{animation:swish 2.6s steps(7) infinite;transform-origin:43px 46px}
.clouds{animation:drift 28s steps(25) infinite alternate}.star{animation:glint 3s infinite}
@media(prefers-reduced-motion:reduce){*{animation:none!important}}
</style>
<g clip-path="url(#round)">
<rect width="900" height="130" fill="url(#sky)"/>
<circle cx="683" cy="53" r="28" fill="%s"/>
<g class="clouds" fill="%s" opacity=".8"><use href="#cloud" x="33" y="38"/><use href="#cloud" transform="translate(290 52) scale(1.5)"/><use href="#cloud" x="579" y="67"/><use href="#cloud" x="787" y="40"/></g>
`, c.TotalContributions, sky, low, orb, cloud)
	if night {
		for i := 0; i < 38; i++ {
			f(`<path class="star" style="animation-delay:-%dms" fill="#fff9e0" d="M%d %dh2v2h-2Z"/>`, i*127, i*137%899, 5+i*31%56)
		}
	} else {
		f(`<path d="M135 33l5 3 5-3m10-7 5 3 5-3m4 13 5 3 5-3" stroke="%s" stroke-width="2" fill="none"/>`, trees)
	}
	f(`<g shape-rendering="crispEdges"><path fill="%s" d="M0 69l58 14 84-29 104 37 66-24 41 11 79-34 71 38 60-18 101 32 90-36 78 21 68-19v70H0Z"/>
 <path fill="%s" d="M0 79l85 15 125-10 45 15 95-13 103 19 100-23 71 10 98-12 72 15 106-19v60H0Z"/>
 <g fill="%s">`, hill, trees, trees)
	for i := 0; i < 46; i++ {
		f(`<use href="#pine" transform="translate(%d %d) scale(%.1f)"/>`, i*20-10, 107-i*7%11, .5+float64(13*i%8)/10)
	}
	f(`</g><path fill="%s" d="M0 118h900v160H0z"/><path fill="%s" d="M0 114h900v5H0z"/>`, ground, tiles[1])
	for i := 0; i < 78; i++ {
		f(`<path fill="%s" d="M%d 114v-4h3v-4h2v8z"/>`, tiles[1], i*97%900)
	}
	f(`<g transform="translate(66 54)"><g class="patrol"><g class="turn"><g class="bounce"><g transform="scale(3)"><g class="stand">%s</g><g class="stride">%s</g></g></g></g></g></g>
 <g transform="translate(414 54)"><g class="tail"><path stroke="#202039" stroke-width="10" fill="none" d="M42 53h23v-4h7v-9"/><path stroke="#7787a3" stroke-width="5" fill="none" d="M42 53h23v-4h7v-9"/></g><g transform="scale(3)">%s</g></g>
 <g transform="translate(711 72)"><g class="breathe"><g transform="scale(3)">%s</g></g><path class="sleep" fill="%s" d="M85 -8v-3h7l-7 7v3h12v-3h-7l7-7v-3H85Z"/></g></g>
 <g font-family="ui-monospace,monospace" font-size="11" fill="%s">`, sprite(walk, "#f79242", "#ae4222"), sprite(stride, "#f79242", "#ae4222"), sprite(sit, "#c3cfdf", "#647492"), sprite(nap, "#f19d52", "#434256"), ink, ink)
	dx := 848.0 / float64(len(c.Weeks))
	prev := -100
	for i, w := range c.Weeks {
		x := 26 + int(float64(i)*dx)
		for _, d := range w.ContributionDays {
			t, _ := time.Parse("2006-01-02", d.Date)
			if t.Day() == 1 && x-prev > 42 && x < 850 {
				f(`<text x="%d" y="139">%s</text>`, x, t.Format("Jan"))
				prev = x
			}
			level := 0
			for _, k := range []int{1, 3, 6, 10} {
				if d.ContributionCount >= k {
					level++
				}
			}
			f(`<rect x="%d" y="%d" width="13" height="11" rx="2" fill="%s"><title>%s · %d</title></rect>`, x, 147+int(t.Weekday())*14, tiles[level], d.Date, d.ContributionCount)
		}
		f("\n")
	}
	f(`<text x="26" y="263">%d contributions · last year</text><text x="702" y="263">Less</text><text x="841" y="263">More</text>`, c.TotalContributions)
	for i, v := range tiles {
		f(`<rect x="%d" y="253" width="13" height="11" rx="2" fill="%s"/>`, 744+18*i, v)
	}
	f("</g></g></svg>\n")
	return out.String()
}
