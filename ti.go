package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
)

func main() {
	var filename string
	var X, Y int
	flag.StringVar(&filename, "i", "", "input file")
	flag.IntVar(&X, "x", 1, "x stride")
	flag.IntVar(&Y, "y", 1, "y stride")
	flag.Parse()
	img, err := show(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
	a := []string{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += Y {
		for x := b.Min.X; x < b.Max.X; x += X {
			var r, g, b uint32
			for yy := 0; yy < Y; yy++ {
				for xx := 0; xx < X; xx++ {
					rr, gg, bb, _ := img.At(x+xx, y+yy).RGBA()
					r += rr
					g += gg
					b += bb
				}
			}
			t := 256 * uint32(X*Y)
			r /= t
			g /= t
			b /= t
			a = append(a, fmt.Sprintf("\x1B[48;2;%d;%d;%dm ", r, g, b))
		}
		a = append(a, "\x1B[0m\n")
	}
	s := strings.Join(a, "")
	fmt.Printf("%s\x1B[0m\n", s)
}

func show(filename string) (image.Image, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}
