// SPDX-License-Identifier: GPL-3.0-or-later

// Convert turns the monster models named in ../SOURCES.txt into models.bin, the
// small file the game draws its slops from. It keeps the shapes and which parts
// are eyes, teeth and dark insides, and leaves the pictures on them behind.
//
//	go run ./internal/underslop/models/convert <folder of models>
//
// It needs running again only when a model is added.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	_ "image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// names are the models kept, in the order the game knows them by.
var names = []string{"cute/Alien", "cute/Bat", "cute/Bee", "cute/Chicken", "cute/Crab", "cute/Cthulhu",
	"cute/Deer", "cute/Demon", "cute/Ghost", "cute/Panda", "cute/Penguin", "cute/Pig", "cute/Skull",
	"cute/YellowDragon", "cute/Yeti", "animated/Dragon", "animated/Skeleton", "animated/Slime",
	"ultimate/Cat", "ultimate/Alien_Horns", "ultimate/Mushnub_Evolved", "ultimate/Orc_Enemy", "ultimate/Alien_Arms", "ultimate/Green_Blob",
	"ultimate/Mushnub", "ultimate/Alpaking_Evolved", "ultimate/Mushroom_King", "ultimate/Wizard", "ultimate/Green_Spiky_Blob",
	"ultimate/Glub_Evolved"}

// What a face is. The game colours each kind its own way.
const (
	body = iota
	dark
	pale
	eye
	pupil
)

type vec [3]float64

func sub(a, b vec) vec { return vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func cross(a, b vec) vec {
	return vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func size(a vec) float64 { return math.Sqrt(a[0]*a[0] + a[1]*a[1] + a[2]*a[2]) }

type face struct {
	at     [3]int
	colour vec
	kind   int
	shade  float64
	island int
	known  bool // Its material said what it is.
}

type model struct {
	places []vec
	faces  []face
}

func read(path string) (*model, error) {
	if _, err := os.Stat(path + ".glb"); err == nil {
		return readPacked(path + ".glb")
	}
	data, err := os.ReadFile(path + ".obj")
	if err != nil {
		return nil, err
	}
	var picture image.Image
	if f, err := os.Open(path + "_Texture.png"); err == nil {
		picture, _, err = image.Decode(f)
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	plain := map[string]vec{}
	if mtl, err := os.ReadFile(path + ".mtl"); err == nil {
		name := ""
		for _, line := range strings.Split(string(mtl), "\n") {
			f := strings.Fields(line)
			if len(f) == 2 && f[0] == "newmtl" {
				name = f[1]
			} else if len(f) == 4 && f[0] == "Kd" {
				plain[name] = vec{number(f[1]), number(f[2]), number(f[3])}
			}
		}
	}
	m := &model{}
	var spots [][2]float64
	use := ""
	lines := bufio.NewScanner(bytes.NewReader(data))
	for lines.Scan() {
		f := strings.Fields(lines.Text())
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "v":
			m.places = append(m.places, vec{number(f[1]), number(f[2]), number(f[3])})
		case "vt":
			spots = append(spots, [2]float64{number(f[1]), number(f[2])})
		case "usemtl":
			use = f[1]
		case "f":
			var at, on []int
			for _, c := range f[1:] {
				parts := strings.Split(c, "/")
				n, err := strconv.Atoi(parts[0])
				if err != nil || n < 1 || n > len(m.places) {
					return nil, fmt.Errorf("%s: a face has a corner %q", path, c)
				}
				at = append(at, n-1)
				if len(parts) > 1 && parts[1] != "" {
					n, err := strconv.Atoi(parts[1])
					if err != nil || n < 1 || n > len(spots) {
						return nil, fmt.Errorf("%s: a face has a corner %q", path, c)
					}
					on = append(on, n-1)
				}
			}
			for i := 2; i < len(at); i++ {
				t := face{at: [3]int{at[0], at[i-1], at[i]}, colour: plain[use]}
				if picture != nil && len(on) == len(at) {
					t.colour = average(picture, spots[on[0]], spots[on[i-1]], spots[on[i]])
				}
				if t.at[0] != t.at[1] && t.at[1] != t.at[2] && t.at[0] != t.at[2] {
					m.faces = append(m.faces, t)
				}
			}
		}
	}
	return m, lines.Err()
}

func number(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		log.Fatal(err)
	}
	return v
}

// average is the colour of a picture over a triangle.
func average(p image.Image, a, b, c [2]float64) vec {
	var sum vec
	const n = 6
	count := 0.0
	r := p.Bounds()
	for i := range n {
		for j := range n - i {
			u, v := (float64(i)+.33)/n, (float64(j)+.33)/n
			w := 1 - u - v
			x, y := a[0]*w+b[0]*u+c[0]*v, a[1]*w+b[1]*u+c[1]*v
			x, y = x-math.Floor(x), y-math.Floor(y)
			red, green, blue, _ := p.At(r.Min.X+int(x*float64(r.Dx()-1)), r.Min.Y+int((1-y)*float64(r.Dy()-1))).RGBA()
			sum[0], sum[1], sum[2] = sum[0]+float64(red)/65535, sum[1]+float64(green)/65535, sum[2]+float64(blue)/65535
			count++
		}
	}
	return vec{sum[0] / count, sum[1] / count, sum[2] / count}
}

func bright(c vec) float64 { return .3*c[0] + .59*c[1] + .11*c[2] }

// islands numbers the pieces that aren't joined to each other.
func (m *model) islands() int {
	// Corners in the same place are the same corner.
	first, same := map[vec]int{}, make([]int, len(m.places))
	for i, p := range m.places {
		if j, ok := first[p]; ok {
			same[i] = j
		} else {
			first[p], same[i] = i, i
		}
	}
	up := make([]int, len(m.places))
	for i := range up {
		up[i] = same[i]
	}
	var top func(int) int
	top = func(i int) int {
		if up[i] != i {
			up[i] = top(up[i])
		}
		return up[i]
	}
	for _, f := range m.faces {
		up[top(f.at[1])] = top(f.at[0])
		up[top(f.at[2])] = top(f.at[0])
	}
	number := map[int]int{}
	for i := range m.faces {
		t := top(m.faces[i].at[0])
		if _, ok := number[t]; !ok {
			number[t] = len(number)
		}
		m.faces[i].island = number[t]
	}
	return len(number)
}

// ball adds a small eight-sided eye.
func (m *model) ball(at vec, r float64) {
	n := len(m.places)
	for _, d := range []vec{{r, 0, 0}, {0, r, 0}, {-r, 0, 0}, {0, -r, 0}, {0, 0, r}, {0, 0, -r}} {
		m.places = append(m.places, vec{at[0] + d[0], at[1] + d[1], at[2] + d[2]})
	}
	for i := range 4 {
		a, b := n+i, n+(i+1)%4
		m.faces = append(m.faces, face{at: [3]int{a, b, n + 4}, island: -1}, face{at: [3]int{b, a, n + 5}, island: -1})
	}
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("say which folder the models are in")
	}
	list := os.Getenv("LIST") != ""
	var out bytes.Buffer
	for _, name := range names {
		m, err := read(filepath.Join(os.Args[1], filepath.FromSlash(name)))
		if err != nil {
			log.Fatal(err)
		}
		count := m.islands()
		if list {
			fmt.Println(name, len(m.places), "places", len(m.faces), "faces")
			for k := range count {
				lo, hi := vec{9, 9, 9}, vec{-9, -9, -9}
				n, b := 0, 0.0
				var c vec
				for _, f := range m.faces {
					if f.island == k {
						n++
						b += bright(f.colour)
						for i := range c {
							c[i] += f.colour[i]
						}
						for _, a := range f.at {
							for i := range lo {
								lo[i], hi[i] = min(lo[i], m.places[a][i]), max(hi[i], m.places[a][i])
							}
						}
					}
				}
				fmt.Printf("  %2d: %3d faces, colour %.2f %.2f %.2f, x %.2f..%.2f up %.2f..%.2f front %.2f..%.2f\n", k, n, c[0]/float64(n), c[1]/float64(n), c[2]/float64(n), lo[0], hi[0], lo[1], hi[1], lo[2], hi[2])
			}
			continue
		}
		switch name {
		case "animated/Slime": // It looks to the side, with its eyes inside it.
			for i, p := range m.places {
				m.places[i] = vec{-p[2], p[1], p[0]}
			}
			out := map[int]bool{}
			for _, f := range m.faces {
				for _, a := range f.at {
					if bright(f.colour) < .1 && !out[a] {
						out[a] = true
						m.places[a][2] += .42
					}
				}
			}
		case "animated/Skeleton": // Its sockets are empty, so it gets eyes.
			for _, x := range []float64{-.27, .27} {
				m.ball(vec{x, 4.02, .5}, .17)
			}
		}
		m.sort(name == "cute/Skull")
		m.write(&out)
	}
	if list {
		return
	}
	if err := os.WriteFile("internal/underslop/models/models.bin", out.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", len(names), "models in", out.Len()/1024, "KB")
}

// sort says what each face is, from its colour and the piece it's part of. A
// hollow head has dark sockets where its eyes should be, and they glow.
func (m *model) sort(hollow bool) {
	type piece struct {
		faces  int
		lo, hi vec
		bright float64
	}
	pieces := map[int]*piece{}
	var all []float64
	most := m.faces[0].island
	for _, f := range m.faces {
		p := pieces[f.island]
		if p == nil {
			p = &piece{lo: vec{99, 99, 99}, hi: vec{-99, -99, -99}}
			pieces[f.island] = p
		}
		p.faces++
		p.bright += bright(f.colour)
		for _, a := range f.at {
			for i := range p.lo {
				p.lo[i], p.hi[i] = min(p.lo[i], m.places[a][i]), max(p.hi[i], m.places[a][i])
			}
		}
		if q := pieces[most]; q == nil || p.faces > q.faces {
			most = f.island
		}
	}
	for _, f := range m.faces {
		if f.island == most && bright(f.colour) > .02 {
			all = append(all, bright(f.colour))
		}
	}
	sort.Float64s(all)
	usual := all[len(all)/2]
	for i := range m.faces {
		f := &m.faces[i]
		p := pieces[f.island]
		b := bright(f.colour)
		if f.known {
			if f.shade = b / usual; f.kind != body {
				f.shade = 1
			}
			continue
		}
		mean := p.bright / float64(p.faces)
		mid := vec{}
		for _, a := range f.at {
			for k := range mid {
				mid[k] += m.places[a][k] / 3
			}
		}
		f.kind, f.shade = body, b/usual
		cream := f.colour[0] > .3 && f.colour[1] > f.colour[0]*.85 && f.colour[2] < f.colour[1]*.9
		switch {
		case f.island < 0:
			f.kind, f.shade = eye, 1
		case hollow && b < usual*.6 && mid[1] > .55 && mid[1] < 1.15 && mid[2] > .2:
			f.kind, f.shade = eye, 1
		case p.faces == 168 || (p.faces == 120 || p.faces == 480) && mean < .16: // An eyeball.
			f.kind, f.shade = eye, 1
			across := vec{}
			for k := range across {
				across[k] = (mid[k] - (p.lo[k]+p.hi[k])/2) / ((p.hi[k] - p.lo[k]) / 2)
			}
			if across[2] > 0 && math.Hypot(across[0], across[1]) < .42 {
				f.kind = pupil
			}
		case f.island == most && b < usual*.45 && mid[2] > .3 && math.Abs(mid[0]) < .3 && mid[1] < 1: // Inside the mouth.
			f.kind, f.shade = dark, 1
		case p.faces <= 20: // A tongue.
			f.kind, f.shade = dark, 1
		case f.island != most && cream: // Teeth and horns.
			f.kind, f.shade = pale, 1
		case p.faces == 112 && mean < .2: // Brows.
			f.kind, f.shade = dark, 1
		}
	}
	// On the whole a body is as light as its magic's colour, and nowhere much
	// darker.
	sum, count := 0.0, 0.0
	for _, f := range m.faces {
		if f.kind == body {
			sum, count = sum+min(f.shade, 1.5), count+1
		}
	}
	for i := range m.faces {
		if f := &m.faces[i]; f.kind == body {
			f.shade = max(.78, min(1.12, f.shade*count/sum))
		}
	}
}

// write puts a model on the end of the file: how many places and faces it has,
// how wide it is, then each place with the way it faces, and each face. Its
// height is 1, and places are ahead, to the right and up.
func (m *model) write(out *bytes.Buffer) {
	low, high := math.Inf(1), math.Inf(-1)
	for _, f := range m.faces {
		for _, a := range f.at {
			low, high = min(low, m.places[a][1]), max(high, m.places[a][1])
		}
	}
	// Corners in the same place share the way they face, so that a rim made by
	// moving them outwards has no gaps.
	number, places := map[vec]int{}, []vec{}
	var facing []vec
	at := make([]int, len(m.places))
	for i, p := range m.places {
		n, ok := number[p]
		if !ok {
			n = len(places)
			number[p] = n
			places, facing = append(places, p), append(facing, vec{})
		}
		at[i] = n
	}
	var faces []face
	for _, f := range m.faces {
		for k := range f.at {
			f.at[k] = at[f.at[k]]
		}
		n := cross(sub(places[f.at[1]], places[f.at[0]]), sub(places[f.at[2]], places[f.at[0]]))
		if size(n) < 1e-9 {
			continue
		}
		for _, a := range f.at {
			for k := range n {
				facing[a][k] += n[k]
			}
		}
		faces = append(faces, f)
	}
	put := func(v any) {
		if err := binary.Write(out, binary.LittleEndian, v); err != nil {
			log.Fatal(err)
		}
	}
	put([2]uint16{uint16(len(places)), uint16(len(faces))})
	tall := high - low
	for i, p := range places {
		put([3]int16{int16(p[2] / tall * 16384), int16(-p[0] / tall * 16384), int16((p[1] - low) / tall * 16384)})
		n := facing[i]
		l := max(size(n), 1e-12)
		put([3]int8{int8(n[2] / l * 127), int8(-n[0] / l * 127), int8(n[1] / l * 127)})
	}
	for _, f := range faces {
		put([3]uint16{uint16(f.at[0]), uint16(f.at[1]), uint16(f.at[2])})
		put([2]uint8{uint8(f.kind), uint8(f.shade * 200)})
	}
}
