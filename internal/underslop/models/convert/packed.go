// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
)

// The Ultimate Monsters are .glb files: a list in JSON, and then a block of
// numbers. This reads only what the game keeps, and trusts nothing it says about
// sizes and places without checking.

type packed struct {
	Accessors []struct {
		BufferView, ByteOffset, ComponentType, Count int
		Type                                         string
	}
	BufferViews []struct{ Buffer, ByteOffset, ByteLength, ByteStride int }
	Materials   []struct {
		Name string
		PBR  struct{ BaseColorFactor []float64 } `json:"pbrMetallicRoughness"`
	}
	Meshes []struct {
		Primitives []struct {
			Attributes map[string]int
			Indices    int
			Material   int
			Mode       *int
		}
	}
	Nodes []struct {
		Name                         string
		Children                     []int
		Translation, Rotation, Scale []float64
		Mesh, Skin                   *int
	}
	Skins []struct {
		InverseBindMatrices int
		Joints              []int
	}
	Animations []struct {
		Name     string
		Channels []struct {
			Sampler int
			Target  struct {
				Node int
				Path string
			}
		}
		Samplers []struct{ Input, Output int }
	}
	block []byte
}

// matrix is three rows of four: how much of x, y and z, and how far to add.
type matrix [3][4]float64

func (m matrix) of(v vec) (to vec) {
	for i := range to {
		to[i] = m[i][0]*v[0] + m[i][1]*v[1] + m[i][2]*v[2] + m[i][3]
	}
	return to
}

func (m matrix) times(o matrix) (to matrix) {
	for i := range 3 {
		for k := range 4 {
			for j := range 3 {
				to[i][k] += m[i][j] * o[j][k]
			}
		}
		to[i][3] += m[i][3]
	}
	return to
}

// numbers gives what an accessor holds, a row for each.
func (p *packed) numbers(n int) ([][]float64, error) {
	bad := errors.New("a list of numbers is out of place")
	if n < 0 || n >= len(p.Accessors) {
		return nil, bad
	}
	a := p.Accessors[n]
	wide := map[string]int{"SCALAR": 1, "VEC2": 2, "VEC3": 3, "VEC4": 4, "MAT4": 16}[a.Type]
	size := map[int]int{5121: 1, 5123: 2, 5125: 4, 5126: 4}[a.ComponentType]
	if wide == 0 || size == 0 || a.BufferView < 0 || a.BufferView >= len(p.BufferViews) || a.Count < 0 || a.Count > 1<<20 {
		return nil, bad
	}
	v := p.BufferViews[a.BufferView]
	step := max(v.ByteStride, wide*size)
	from := v.ByteOffset + a.ByteOffset
	if v.Buffer != 0 || v.ByteOffset < 0 || a.ByteOffset < 0 || step > 1<<10 || from < 0 || from > len(p.block) || a.Count > 0 && from+step*(a.Count-1)+wide*size > len(p.block) {
		return nil, bad
	}
	rows := make([][]float64, a.Count)
	for i := range rows {
		rows[i] = make([]float64, wide)
		for k := range wide {
			at := p.block[from+i*step+k*size:]
			switch a.ComponentType {
			case 5121:
				rows[i][k] = float64(at[0])
			case 5123:
				rows[i][k] = float64(binary.LittleEndian.Uint16(at))
			case 5125:
				rows[i][k] = float64(binary.LittleEndian.Uint32(at))
			default:
				rows[i][k] = float64(math.Float32frombits(binary.LittleEndian.Uint32(at)))
			}
			if math.IsNaN(rows[i][k]) || math.IsInf(rows[i][k], 0) {
				return nil, bad
			}
		}
	}
	return rows, nil
}

func moved(t, r, s []float64) (matrix, error) {
	if t == nil {
		t = []float64{0, 0, 0}
	}
	if r == nil {
		r = []float64{0, 0, 0, 1}
	}
	if s == nil {
		s = []float64{1, 1, 1}
	}
	if len(t) != 3 || len(r) != 4 || len(s) != 3 {
		return matrix{}, errors.New("a piece isn't placed properly")
	}
	x, y, z, w := r[0], r[1], r[2], r[3]
	return matrix{
		{(1 - 2*(y*y+z*z)) * s[0], 2 * (x*y - z*w) * s[1], 2 * (x*z + y*w) * s[2], t[0]},
		{2 * (x*y + z*w) * s[0], (1 - 2*(x*x+z*z)) * s[1], 2 * (y*z - x*w) * s[2], t[1]},
		{2 * (x*z - y*w) * s[0], 2 * (y*z + x*w) * s[1], (1 - 2*(x*x+y*y)) * s[2], t[2]},
	}, nil
}

// readPacked reads a model as it stands at the start of its idling, which is less
// stiff than how it was built. Its materials' names say what each part is.
func readPacked(path string) (*model, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	wrong := func(why any) (*model, error) { return nil, fmt.Errorf("%s: %v", path, why) }
	if len(data) < 28 || string(data[:4]) != "glTF" {
		return wrong("not a .glb file")
	}
	long := int(binary.LittleEndian.Uint32(data[12:]))
	if long > len(data)-28 {
		return wrong("its list is cut short")
	}
	p := &packed{block: data[20+long+8:]}
	if err := json.Unmarshal(data[20:20+long], p); err != nil {
		return wrong(err)
	}
	for _, a := range p.Animations {
		if !strings.HasSuffix(a.Name, "|Idle") && !strings.HasSuffix(a.Name, "|Flying_Idle") {
			continue
		}
		for _, c := range a.Channels {
			if c.Sampler < 0 || c.Sampler >= len(a.Samplers) || c.Target.Node < 0 || c.Target.Node >= len(p.Nodes) {
				return wrong("a movement of nothing")
			}
			rows, err := p.numbers(a.Samplers[c.Sampler].Output)
			if err != nil || len(rows) == 0 {
				return wrong("a movement with nothing in it")
			}
			n := &p.Nodes[c.Target.Node]
			switch c.Target.Path {
			case "translation":
				n.Translation = rows[0]
			case "rotation":
				n.Rotation = rows[0]
			case "scale":
				n.Scale = rows[0]
			}
		}
	}
	// Where every piece is, from the ones it hangs from.
	from := make([]int, len(p.Nodes))
	for i := range from {
		from[i] = -1
	}
	for i, n := range p.Nodes {
		for _, c := range n.Children {
			if c < 0 || c >= len(from) || from[c] >= 0 {
				return wrong("its pieces hang wrongly")
			}
			from[c] = i
		}
	}
	place := func(n int) (matrix, error) {
		if n < 0 || n >= len(p.Nodes) {
			return matrix{}, errors.New("a piece that isn't there")
		}
		all, err := moved(p.Nodes[n].Translation, p.Nodes[n].Rotation, p.Nodes[n].Scale)
		for up, deep := from[n], 0; up >= 0 && err == nil; up, deep = from[up], deep+1 {
			if deep > len(from) {
				return all, errors.New("its pieces go round in a ring")
			}
			var m matrix
			m, err = moved(p.Nodes[up].Translation, p.Nodes[up].Rotation, p.Nodes[up].Scale)
			all = m.times(all)
		}
		return all, err
	}

	m := &model{}
	for i, n := range p.Nodes {
		if n.Mesh == nil {
			continue
		}
		if *n.Mesh < 0 || *n.Mesh >= len(p.Meshes) {
			return wrong("a mesh that isn't there")
		}
		var joints []matrix
		if n.Skin != nil {
			if *n.Skin < 0 || *n.Skin >= len(p.Skins) {
				return wrong("a skin that isn't there")
			}
			s := p.Skins[*n.Skin]
			back, err := p.numbers(s.InverseBindMatrices)
			if err != nil || len(back) != len(s.Joints) || len(back) > 0 && len(back[0]) != 16 {
				return wrong("a skin that doesn't fit")
			}
			for k, j := range s.Joints {
				at, err := place(j)
				if err != nil {
					return wrong(err)
				}
				var b matrix
				for r := range 3 {
					for c := range 4 {
						b[r][c] = back[k][c*4+r]
					}
				}
				joints = append(joints, at.times(b))
			}
		}
		own, err := place(i)
		if err != nil {
			return wrong(err)
		}
		for _, q := range p.Meshes[*n.Mesh].Primitives {
			if q.Mode != nil && *q.Mode != 4 || q.Material < 0 || q.Material >= len(p.Materials) {
				return wrong("a part this can't read")
			}
			spots, err := p.numbers(q.Attributes["POSITION"])
			if err != nil || len(spots) > 0 && len(spots[0]) != 3 {
				return wrong("a part without places")
			}
			corners, err := p.numbers(q.Indices)
			if err != nil || len(corners)%3 != 0 {
				return wrong("a part without faces")
			}
			var which, much [][]float64
			if joints != nil {
				which, err = p.numbers(q.Attributes["JOINTS_0"])
				if err == nil {
					much, err = p.numbers(q.Attributes["WEIGHTS_0"])
				}
				if err != nil || len(which) != len(spots) || len(much) != len(spots) {
					return wrong("a part that doesn't fit its skin")
				}
			}
			first := len(m.places)
			for k, s := range spots {
				at, v := vec{}, vec(s)
				if joints == nil {
					at = own.of(v)
				}
				if joints != nil {
					for c := range which[k] {
						j := int(which[k][c])
						if much[k][c] == 0 {
							continue
						}
						if j >= len(joints) {
							return wrong("a corner on no joint")
						}
						w := joints[j].of(v)
						for x := range at {
							at[x] += w[x] * much[k][c]
						}
					}
				}
				m.places = append(m.places, at)
			}
			kind, colour := kindOf(p.Materials[q.Material].Name), vec{1, 1, 1}
			copy(colour[:], p.Materials[q.Material].PBR.BaseColorFactor)
			for k := 0; k < len(corners); k += 3 {
				f := face{colour: colour, kind: kind, known: true}
				for c := range f.at {
					n := int(corners[k+c][0])
					if n >= len(spots) {
						return wrong("a face with a corner that isn't there")
					}
					f.at[c] = first + n
				}
				if f.at[0] != f.at[1] && f.at[1] != f.at[2] && f.at[0] != f.at[2] {
					m.faces = append(m.faces, f)
				}
			}
		}
	}
	if len(m.faces) == 0 || len(m.places) > 1<<16-1 {
		return wrong("no shape in it, or too much of one")
	}
	return m, nil
}

// kindOf says what a part is from what its maker called its material.
func kindOf(material string) int {
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(material, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("Eye_White"):
		return eye
	case has("Eye_Black"):
		return pupil
	case has("Tongue", "Mouth"):
		return dark
	case has("Teeth", "Spikes", "Gold", "Metal"):
		return pale
	}
	return body
}
