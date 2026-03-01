// Copyright (c) 2026, Ben Noordhuis <info@bnoordhuis.nl>
//
// Permission to use, copy, modify, and/or distribute this software for any
// purpose with or without fee is hereby granted, provided that the above
// copyright notice and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
// WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
// MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
// ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
// WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
// ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
// OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
)

// 0 		<space>
// 1 ▘		Quadrant Upper Left
// 2 ▝		Quadrant Upper Right
// 3 ▀		Upper Half Block
// 4 ▖		Quadrant Lower Left
// 5 ▌		Left Half Block
// 6 ▞		Quadrant Upper Right and Lower Left
// 7 ▛		Quadrant Upper Left and Upper Right and Lower Left
// 8 ▗		Quadrant Lower Right
// 9 ▚		Quadrant Upper Left and Lower Right
// A ▐		Right Half Block
// B ▜		Quadrant Upper Left and Upper Right and Lower Right
// C ▄		Lower Half Block
// D ▙		Quadrant Upper Left and Lower Left and Lower Right
// E ▟		Quadrant Upper Right and Lower Left and Lower Right
// F █		Full Block
var magic = " ▘▝▀▖▌▞▛▗▚▐▜▄▙▟█"
var runes = [16]rune{0x20, 0x2598, 0x259d, 0x2580, 0x2596, 0x258c, 0x259e, 0x259b, 0x2597, 0x259a, 0x2590, 0x259c, 0x2584, 0x2599, 0x259f, 0x2588}

func main() {
	flag.Parse()
	for _, filename := range flag.Args() {
		img, err := load(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s\n", err)
			os.Exit(1)
		}
		s := render(img)
		fmt.Printf("%s\x1B[0m\n", s)
	}
}

func load(filename string) (image.Image, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

// FIXME too basic dithering/quantization algorithm
func render(img image.Image) string {
	a := []string{}
	b := img.Bounds()
	oldfg := ""
	oldbg := ""
	var p [4]color.Color
	var l [4]uint16
	for y := b.Min.Y; y+1 < b.Max.Y; y += 2 {
		for x := b.Min.X; x+1 < b.Max.X; x += 2 {
			p[0] = img.At(x+0, y+0)
			p[1] = img.At(x+1, y+0)
			p[2] = img.At(x+0, y+1)
			p[3] = img.At(x+1, y+1)

			for i := 0; i < 4; i++ {
				l[i] = luminosity(p[i])
			}

			lo := min(min(l[0], l[1]), min(l[2], l[3]))
			hi := max(max(l[0], l[1]), max(l[2], l[3]))

			var bgs, fgs uint32
			var bg, fg [3]uint32
			var bitmap int
			for i := 0; i < 4; i++ {
				var a *[3]uint32
				if background(l[i], lo, hi) {
					a = &bg
					bgs++
				} else {
					a = &fg
					fgs++
					bitmap |= 1 << i
				}
				r, g, b, _ := p[i].RGBA()
				(*a)[0] += r
				(*a)[1] += g
				(*a)[2] += b
			}

			if bgs > 0 {
				if bgs > 1 {
					bg[0] /= bgs
					bg[1] /= bgs
					bg[2] /= bgs
				}
				newbg := fmt.Sprintf("\x1B[48;2;%d;%d;%dm", bg[0]/256, bg[1]/256, bg[2]/256)
				if newbg != oldbg {
					a = append(a, newbg)
					oldbg = newbg
				}
			}
			if fgs > 0 {
				if fgs > 1 {
					fg[0] /= fgs
					fg[1] /= fgs
					fg[2] /= fgs
				}
				newfg := fmt.Sprintf("\x1B[38;2;%d;%d;%dm", fg[0]/256, fg[1]/256, fg[2]/256)
				if newfg != oldfg {
					a = append(a, newfg)
					oldfg = newfg
				}
			}
			a = append(a, string(runes[bitmap]))
		}
		a = append(a, "\x1B[0m\n")
	}
	return strings.Join(a, "")
}

func luminosity(c color.Color) uint16 {
	// r, g and b are in range 0-65535 inclusive
	r, g, b, _ := c.RGBA()
	// luminosity is also in range 0-65535 because coefficients sum to 1.0
	return uint16(0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b))
}

func background(l, lo, hi uint16) bool {
	return dist(l, lo) > dist(l, hi)
}

func dist(a, b uint16) uint16 {
	if a > b {
		return a - b
	} else {
		return b - a
	}
}
