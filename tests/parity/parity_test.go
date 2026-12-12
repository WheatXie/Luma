package parity

// Deterministic TypeScript-vs-Go visual parity check for Luma scenes.
//
// The test renders the original Bun/TypeScript scenes through the real
// HybridSurface paint path and the Go ports through art.Buffer +
// PaintClearedBuffer, then compares every final half-block cell color.
//
// Go scene randomness is pinned by copying internal/scenes sources to a temp
// directory, replacing rand.Float64() with the constant 0.42, and compiling
// the emitter with go -overlay. Production files are never modified.
//
// Run with:
//
//	LUMA_PARITY=1 go test ./tests/parity -run TestTSGoSceneParity -v
//
// Optional environment:
//
//	LUMA_PARITY_TOLERANCE=1   max per-channel delta treated as rounding noise
//	LUMA_PARITY_ARTIFACTS=dir copy go.json/ts.json/overlay.json there
//	LUMA_PARITY_BUN=/path/to/bun
//
// The test is skipped unless LUMA_PARITY=1 because it needs Bun, the native
// OpenTUI test renderer, and a full go toolchain recompile.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

const fixedRandom = 0.42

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

type sample struct {
	Scene string
	Geom  string
	Label string
	X, Y  int
	Go    cellRow
	TS    cellRow
	Delta int
}

type captureStats struct {
	Scene    string
	Geom     string
	Label    string
	Cells    int
	Exact    int
	Noisy    int
	Diverged int
	MaxDelta int
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("repo root %s does not contain go.mod: %v", root, err)
	}
	return root
}

func envInt(name string, fallback int) int {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return fallback
	}
	return v
}

// writePinnedScenes copies the production scene sources to dir and pins
// rand.Float64() to 0.42. It returns the go -overlay JSON path.
func writePinnedScenes(t *testing.T, root, dir string) string {
	t.Helper()
	srcDir := filepath.Join(root, "internal", "scenes")
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		t.Fatalf("read scenes dir: %v", err)
	}
	pinDir := filepath.Join(dir, "scenes")
	if err := os.MkdirAll(pinDir, 0o755); err != nil {
		t.Fatalf("mkdir pinned scenes: %v", err)
	}

	replace := map[string]string{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		original := filepath.Join(srcDir, name)
		source, err := os.ReadFile(original)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		text := strings.ReplaceAll(string(source), "\t\"math/rand/v2\"\n", "")
		if strings.Contains(text, "rand.") {
			text = strings.ReplaceAll(text, "rand.Float64()", strconv.FormatFloat(fixedRandom, 'f', -1, 64))
		}
		if strings.Contains(text, "rand.") {
			t.Fatalf("%s still uses rand after pinning; extend writePinnedScenes", name)
		}
		pinned := filepath.Join(pinDir, name)
		if err := os.WriteFile(pinned, []byte(text), 0o644); err != nil {
			t.Fatalf("write %s: %v", pinned, err)
		}
		absOriginal, err := filepath.Abs(original)
		if err != nil {
			t.Fatalf("abs %s: %v", original, err)
		}
		absPinned, err := filepath.Abs(pinned)
		if err != nil {
			t.Fatalf("abs %s: %v", pinned, err)
		}
		replace[absOriginal] = absPinned
	}
	if len(replace) == 0 {
		t.Fatal("no scene sources found to pin")
	}

	overlayPath := filepath.Join(dir, "overlay.json")
	payload, err := json.MarshalIndent(struct {
		Replace map[string]string `json:"Replace"`
	}{Replace: replace}, "", "  ")
	if err != nil {
		t.Fatalf("marshal overlay: %v", err)
	}
	if err := os.WriteFile(overlayPath, payload, 0o644); err != nil {
		t.Fatalf("write overlay: %v", err)
	}
	return overlayPath
}

func runCommand(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "NO_COLOR=1")
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("%s %s timed out\n%s", name, strings.Join(args, " "), out)
	}
	if err != nil {
		t.Fatalf("%s %s failed: %v\n%s", name, strings.Join(args, " "), err, out)
	}
	return string(out)
}

func loadOutput(t *testing.T, path, side string) output {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s output: %v", side, err)
	}
	var out output
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode %s output: %v", side, err)
	}
	if out.Random != fixedRandom {
		t.Fatalf("%s harness random pin = %v, want %v", side, out.Random, fixedRandom)
	}
	return out
}

func cellDelta(a, b cellRow) (delta int, charDiff bool) {
	if a.Char != b.Char {
		charDiff = true
	}
	for _, pair := range [][2]int{
		{a.Fg[0], b.Fg[0]}, {a.Fg[1], b.Fg[1]}, {a.Fg[2], b.Fg[2]},
		{a.Bg[0], b.Bg[0]}, {a.Bg[1], b.Bg[1]}, {a.Bg[2], b.Bg[2]},
	} {
		d := pair[0] - pair[1]
		if d < 0 {
			d = -d
		}
		if d > delta {
			delta = d
		}
	}
	return delta, charDiff
}

func TestTSGoSceneParity(t *testing.T) {
	if os.Getenv("LUMA_PARITY") != "1" {
		t.Skip("set LUMA_PARITY=1 to run the Bun-vs-Go scene parity matrix (needs Bun/OpenTUI native renderer)")
	}
	root := repoRoot(t)
	specPath := filepath.Join(root, "tests", "parity", "parity_spec.json")
	rawSpec, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read parity spec: %v", err)
	}
	var ps spec
	if err := json.Unmarshal(rawSpec, &ps); err != nil {
		t.Fatalf("decode parity spec: %v", err)
	}

	bun := os.Getenv("LUMA_PARITY_BUN")
	if bun == "" {
		bun = filepath.Join(root, "node_modules", ".bin", "bun")
	}
	if _, err := os.Stat(bun); err != nil {
		t.Skipf("bun not available at %s (set LUMA_PARITY_BUN): %v", bun, err)
	}

	tolerance := envInt("LUMA_PARITY_TOLERANCE", 1)
	artifactsDir := os.Getenv("LUMA_PARITY_ARTIFACTS")

	work := t.TempDir()
	overlayPath := writePinnedScenes(t, root, work)
	goJSON := filepath.Join(work, "go.json")
	tsJSON := filepath.Join(work, "ts.json")

	t.Logf("rendering Go scenes with pinned rand via %s", overlayPath)
	goStdout := runCommand(t, root, "go", "run", "-overlay="+overlayPath, "./tests/parity/emit",
		"-out", goJSON, "-spec", specPath)
	if strings.TrimSpace(goStdout) != "" {
		t.Logf("go emit: %s", strings.TrimSpace(goStdout))
	}

	t.Logf("rendering TypeScript scenes via %s", bun)
	tsStdout := runCommand(t, root, bun, "tests/parity/ts_harness.ts", tsJSON, specPath)
	if strings.TrimSpace(tsStdout) != "" {
		t.Logf("ts emit: %s", strings.TrimSpace(tsStdout))
	}

	goOut := loadOutput(t, goJSON, "go")
	tsOut := loadOutput(t, tsJSON, "typescript")

	if artifactsDir != "" {
		if err := os.MkdirAll(artifactsDir, 0o755); err != nil {
			t.Fatalf("mkdir artifacts dir: %v", err)
		}
		for _, pair := range [][2]string{
			{goJSON, "go.json"},
			{tsJSON, "ts.json"},
			{overlayPath, "overlay.json"},
		} {
			data, err := os.ReadFile(pair[0])
			if err != nil {
				t.Fatalf("read artifact %s: %v", pair[0], err)
			}
			if err := os.WriteFile(filepath.Join(artifactsDir, pair[1]), data, 0o644); err != nil {
				t.Fatalf("write artifact %s: %v", pair[1], err)
			}
		}
		t.Logf("artifacts copied to %s", artifactsDir)
	}

	type captureKey struct {
		scene string
		cols  int
		rows  int
		label string
	}
	flatten := func(out output, side string) map[captureKey][]cellRow {
		result := make(map[captureKey][]cellRow)
		for _, scene := range out.Scenes {
			for _, geom := range scene.Geometries {
				for _, cap := range geom.Captures {
					key := captureKey{scene.ID, geom.Cols, geom.Rows, cap.Label}
					if _, exists := result[key]; exists {
						t.Fatalf("%s output repeats capture %+v", side, key)
					}
					result[key] = cap.Cells
				}
			}
		}
		return result
	}
	goCells := flatten(goOut, "go")
	tsCells := flatten(tsOut, "typescript")

	keys := make([]captureKey, 0, len(goCells))
	for key := range goCells {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].scene != keys[j].scene {
			return keys[i].scene < keys[j].scene
		}
		if keys[i].cols != keys[j].cols {
			return keys[i].cols > keys[j].cols
		}
		if keys[i].rows != keys[j].rows {
			return keys[i].rows > keys[j].rows
		}
		return keys[i].label < keys[j].label
	})

	var allStats []captureStats
	var samples []sample
	samplesPerCapture := make(map[captureKey]int)
	totalCells, totalExact, totalNoisy, totalDiverged := 0, 0, 0, 0
	maxDeltaSeen := 0

	for _, key := range keys {
		tsList, ok := tsCells[key]
		if !ok {
			t.Errorf("TypeScript output is missing capture %+v", key)
			continue
		}
		goList := goCells[key]
		if len(goList) != len(tsList) {
			t.Errorf("%s %dx%d %s: cell count go=%d ts=%d", key.scene, key.cols, key.rows, key.label, len(goList), len(tsList))
			continue
		}
		st := captureStats{
			Scene: key.scene,
			Geom:  fmt.Sprintf("%dx%d", key.cols, key.rows),
			Label: key.label,
			Cells: len(goList),
		}
		for i := range goList {
			delta, charDiff := cellDelta(goList[i], tsList[i])
			totalCells++
			if delta > st.MaxDelta {
				st.MaxDelta = delta
			}
			if delta > maxDeltaSeen {
				maxDeltaSeen = delta
			}
			switch {
			case delta == 0 && !charDiff:
				st.Exact++
				totalExact++
			case delta <= tolerance && !charDiff:
				st.Noisy++
				totalNoisy++
			default:
				st.Diverged++
				totalDiverged++
				if len(samples) < 32 && samplesPerCapture[key] < 3 {
					samplesPerCapture[key]++
					samples = append(samples, sample{
						Scene: key.scene,
						Geom:  st.Geom,
						Label: key.label,
						X:     i % key.cols,
						Y:     i / key.cols,
						Go:    goList[i],
						TS:    tsList[i],
						Delta: delta,
					})
				}
			}
		}
		allStats = append(allStats, st)
	}

	// Detect extraneous TypeScript captures.
	for key := range tsCells {
		if _, ok := goCells[key]; !ok {
			t.Errorf("TypeScript output has extra capture %+v", key)
		}
	}

	for _, st := range allStats {
		if st.Diverged > 0 || st.MaxDelta > tolerance {
			t.Logf("%-16s %-7s %-11s cells=%5d exact=%5d noisy=%5d diverged=%5d maxΔ=%d",
				st.Scene, st.Geom, st.Label, st.Cells, st.Exact, st.Noisy, st.Diverged, st.MaxDelta)
		}
	}

	t.Logf("TOTAL cells=%d exact=%d withinTolerance=%d diverged=%d tolerance=%d maxDelta=%d",
		totalCells, totalExact, totalNoisy, totalDiverged, tolerance, maxDeltaSeen)

	for _, s := range samples {
		t.Logf("SAMPLE %-16s %-7s %-11s (%3d,%3d) go(char=%d fg=%v bg=%v) ts(char=%d fg=%v bg=%v) maxΔ=%d",
			s.Scene, s.Geom, s.Label, s.X, s.Y, s.Go.Char, s.Go.Fg, s.Go.Bg, s.TS.Char, s.TS.Fg, s.TS.Bg, s.Delta)
	}

	if totalDiverged > 0 || totalCells == 0 {
		t.Fatalf("TS/Go scene parity failed: %d/%d cells exceed tolerance %d (max delta %d)\nrepro: LUMA_PARITY=1 go test ./tests/parity -run TestTSGoSceneParity -v",
			totalDiverged, totalCells, tolerance, maxDeltaSeen)
	}
}
