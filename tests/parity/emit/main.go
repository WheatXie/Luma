// Command emit renders every Luma scene with the deterministic parity spec and
// writes final half-block cell colors as JSON. It is intended to be built with
// a go -overlay that pins rand.Float64 to 0.42; tests/parity/parity_test.go
// generates that overlay in a temp directory. Running it without an overlay is
// allowed but produces nondeterministic frames.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"unicode/utf8"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/scenes"
)

const fixedRandom = 0.42

var sceneOrder = []string{
	"planet",
	"sakura_lake",
	"forest_campfire",
	"silver_tide",
	"rainy_night",
}

type geometrySpec struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

type frameSpec struct {
	DT       float64 `json:"dt"`
	Running  bool    `json:"running"`
	Paused   bool    `json:"paused"`
	Progress float64 `json:"progress"`
	Burst    bool    `json:"burst"`
	Capture  *string `json:"capture"`
}

type spec struct {
	Geometries []geometrySpec `json:"geometries"`
	Frames     []frameSpec    `json:"frames"`
}

type cellRow struct {
	Char int    `json:"char"`
	Fg   [3]int `json:"fg"`
	Bg   [3]int `json:"bg"`
}

type capture struct {
	Label string    `json:"label"`
	Cells []cellRow `json:"cells"`
}

type geometryOut struct {
	Cols     int       `json:"cols"`
	Rows     int       `json:"rows"`
	Captures []capture `json:"captures"`
}

type sceneOut struct {
	ID         string        `json:"id"`
	Geometries []geometryOut `json:"geometries"`
}

type output struct {
	Format  string     `json:"format"`
	Runtime string     `json:"runtime"`
	Random  float64    `json:"random"`
	Scenes  []sceneOut `json:"scenes"`
}

func readCells(buf *art.Buffer, cols, rows int) []cellRow {
	cells := make([]cellRow, cols*rows)
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			c, ok := buf.CellAt(x, y)
			if !ok {
				panic(fmt.Sprintf("CellAt(%d,%d) failed for %dx%d buffer", x, y, cols, rows))
			}
			r, _ := utf8.DecodeRuneInString(c.Content)
			cells[y*cols+x] = cellRow{
				Char: int(r),
				Fg:   [3]int{int(c.Fg.R), int(c.Fg.G), int(c.Fg.B)},
				Bg:   [3]int{int(c.Bg.R), int(c.Bg.G), int(c.Bg.B)},
			}
		}
	}
	return cells
}

func run(specPath, outPath string) error {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return err
	}
	var s spec
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}

	out := output{
		Format:  "luma-parity-cells-v1 (char,fgR,fgG,fgB,bgR,bgG,bgB per cell, row-major)",
		Runtime: runtime.Version(),
		Random:  fixedRandom,
		Scenes:  make([]sceneOut, 0, len(sceneOrder)),
	}

	for _, id := range sceneOrder {
		so := sceneOut{ID: id, Geometries: make([]geometryOut, 0, len(s.Geometries))}

		for _, g := range s.Geometries {
			sceneMap := scenes.CreateSceneMap()
			scene, ok := sceneMap[id]
			if !ok {
				return fmt.Errorf("scene %q missing from registry", id)
			}
			surface := art.NewHybridSurface(g.Cols, g.Rows)
			buffer := art.NewBuffer(g.Cols, g.Rows)

			time := 0.0
			captures := make([]capture, 0, len(s.Frames))

			for _, f := range s.Frames {
				time += f.DT
				ctx := art.SceneContext{
					Cols:      g.Cols,
					Rows:      g.Rows,
					DT:        f.DT,
					Time:      time,
					IsRunning: f.Running,
					IsPaused:  f.Paused,
					Progress:  f.Progress,
				}
				if f.Burst {
					scene.OnBurst(g.Cols, g.Rows)
				}
				scene.Update(ctx)
				scene.Render(surface, ctx)

				if f.Capture != nil {
					buffer.Clear()
					surface.PaintClearedBuffer(buffer, 0, g.Rows)
					captures = append(captures, capture{
						Label: *f.Capture,
						Cells: readCells(buffer, g.Cols, g.Rows),
					})
				}
			}

			so.Geometries = append(so.Geometries, geometryOut{
				Cols:     g.Cols,
				Rows:     g.Rows,
				Captures: captures,
			})
		}

		out.Scenes = append(out.Scenes, so)
	}

	encoded, err := json.Marshal(out)
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, encoded, 0o644)
}

func main() {
	out := flag.String("out", "", "output JSON path")
	specPath := flag.String("spec", "tests/parity/parity_spec.json", "parity spec JSON path")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "usage: emit -out <out.json> [-spec <spec.json>]")
		os.Exit(2)
	}
	if err := run(*specPath, *out); err != nil {
		fmt.Fprintln(os.Stderr, "emit:", err)
		os.Exit(1)
	}
}
