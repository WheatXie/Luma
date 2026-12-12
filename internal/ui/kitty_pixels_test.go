package ui

// Kitty RGBA pixel parity: decodes the zlib+base64 payloads from real Kitty APC
// sequences produced by the original TypeScript renderers and by the Go ports,
// then compares the raw RGBA bytes. Skipped unless LUMA_PARITY=1 because it
// needs Bun and the native OpenTUI test renderer, like tests/parity.

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
)

const kittyParityScript = `
import { FrameBufferRenderable } from "@opentui/core";
import { createTestRenderer } from "@opentui/core/testing";
import { SlotDrawer } from "./src/render/drawer.ts";
import { HybridSurface } from "./src/render/surface.ts";
import { getMessages } from "./src/i18n.ts";
import { KittyPetRenderer } from "./src/render/kittyPet.ts";
import { KittyOverlay } from "./src/render/kittyOverlay.ts";

Math.random = () => 0.42;

const drawerSlots = [
  { id: "a", slotIndex: 0, name: "Deep Work", emblem: "lotus", accent: "pink", mode: "countdown", targetSeconds: 1500, elapsedSeconds: 300, totalFocusedSeconds: 0, status: "running", activeSessionId: null, updatedAt: 0, createdAt: 0 },
  { id: "b", slotIndex: 1, name: "阅读", emblem: "diamond", accent: "lavender", mode: "countdown", targetSeconds: 3600, elapsedSeconds: 600, totalFocusedSeconds: 0, status: "paused", activeSessionId: null, updatedAt: 0, createdAt: 0 },
  { id: "c", slotIndex: 2, name: "Flow Session", emblem: "pinwheel", accent: "mint", mode: "flow", targetSeconds: 0, elapsedSeconds: 754, totalFocusedSeconds: 0, status: "idle", activeSessionId: null, updatedAt: 0, createdAt: 0 },
  { id: "d", slotIndex: 3, name: "Done Task", emblem: "rings", accent: "teal", mode: "countdown", targetSeconds: 900, elapsedSeconds: 900, totalFocusedSeconds: 0, status: "completed", activeSessionId: null, updatedAt: 0, createdAt: 0 },
  null,
  null,
];

async function setup(cols, rows) {
  const tr = await createTestRenderer({ width: cols, height: rows });
  const fb = new FrameBufferRenderable(tr.renderer, { width: cols, height: rows });
  tr.renderer.root.add(fb);
  const surface = new HybridSurface();
  surface.resize(cols, rows);
  surface.fillBgGradientY([20, 30, 40], [40, 50, 60]);
  return { tr, fbuf: fb.frameBuffer, surface };
}

async function drawerSequence(metrics) {
  const env = await setup(80, 24);
  const writes = [];
  const d = new SlotDrawer(env.tr.renderer, (s) => writes.push(s));
  const opts = {
    slots: drawerSlots,
    messages: getMessages("zh"),
    activeSlot: 0,
    drawerCursor: 2,
    unseenCompleted: new Set([3]),
    time: 1,
    dt: 0.016,
    topY: 1,
    bottomY: 23,
    kittyGraphics: true,
    cellMetrics: metrics,
  };
  d.render(env.fbuf, env.surface, { ...opts, isOpen: false });
  const openStart = writes.length;
  for (let i = 0; i < 30; i++) d.render(env.fbuf, env.surface, { ...opts, isOpen: true, dt: 0.08 });
  const openWidth = d.getCurrentWidth();
  const openEnd = writes.length;
  for (let i = 0; i < 40; i++) d.render(env.fbuf, env.surface, { ...opts, isOpen: false, dt: 0.08 });
  const result = { writes, openWidth, openStart, openEnd };
  await env.tr.dispose();
  return result;
}

const petStates = [
  { coat: "calico", action: "sit_idle", actionElapsed: 0, x: 10.0, facing: 1, time: 0.3, isBlinking: false, particles: [], bug: null },
  { coat: "calico", action: "walk_right", actionElapsed: 0, x: 12.4, facing: 1, time: 0.25, isBlinking: false, particles: [], bug: null },
  { coat: "calico", action: "run_right", actionElapsed: 0, x: 8.0, facing: -1, time: 0.2, isBlinking: false, particles: [], bug: null },
];

async function petFrame(state) {
  const env = await setup(80, 24);
  const writes = [];
  const r = new KittyPetRenderer(env.tr.renderer, (s) => writes.push(s));
  r.render(env.fbuf, env.surface, state, 22, 3);
  await env.tr.dispose();
  return writes;
}

async function overlaySequence(w, h, cellCols, cellRows, col, row) {
  const writes = [];
  const o = new KittyOverlay({ imageId: 12345, placementId: 7, zIndex: 1, writer: (s) => writes.push(s) });
  const rgba = new Uint8Array(w * h * 4);
  let s = 0x12345678 >>> 0;
  for (let i = 0; i < rgba.length; i++) {
    s = (s ^ (s << 13)) >>> 0;
    s = (s ^ (s >>> 17)) >>> 0;
    s = (s ^ (s << 5)) >>> 0;
    rgba[i] = s & 0xff;
  }
  o.placeRgba(col, row, cellCols, cellRows, w, h, rgba);
  return writes;
}

const out = { drawer: {}, pet: {}, overlay: {} };
out.drawer.m8x16 = await drawerSequence({ cellPxW: 8, cellPxH: 16 });
out.drawer.m10x20 = await drawerSequence({ cellPxW: 10, cellPxH: 20 });
for (const state of petStates) {
  out.pet[state.action] = await petFrame(state);
  const ghost = { ...state, coat: "ghost" };
  out.pet["ghost_" + state.action] = await petFrame(ghost);
}
out.overlay.small = await overlaySequence(8, 8, 2, 2, 1, 2);
out.overlay.chunked = await overlaySequence(100, 100, 5, 5, 0, 0);
console.log(JSON.stringify(out));
`

type tsDrawerStage struct {
	Writes    []string `json:"writes"`
	OpenWidth int      `json:"openWidth"`
	OpenStart int      `json:"openStart"`
	OpenEnd   int      `json:"openEnd"`
}

type tsPixelOutput struct {
	Drawer  map[string]tsDrawerStage `json:"drawer"`
	Pet     map[string][]string      `json:"pet"`
	Overlay map[string][]string      `json:"overlay"`
}

type seqRecorder struct {
	writes []string
}

func (w *seqRecorder) Write(p []byte) (int, error) {
	w.writes = append(w.writes, string(p))
	return len(p), nil
}

type apcImage struct {
	w, h int
	rgba []byte
}

type apcWrite struct {
	places  []apcImage
	deletes int
}

func parseIntParam(params, key string) (int, bool) {
	i := strings.Index(params, key+"=")
	if i < 0 {
		return 0, false
	}
	j := i + len(key) + 1
	k := j
	for k < len(params) && params[k] >= '0' && params[k] <= '9' {
		k++
	}
	if k == j {
		return 0, false
	}
	v, err := strconv.Atoi(params[j:k])
	if err != nil {
		return 0, false
	}
	return v, true
}

// parseAPCWrite decodes one writer call. A call is one placeRgba (possibly
// split into Kitty continuation chunks) or one hide/delete APC.
func parseAPCWrite(s string) (apcWrite, error) {
	var out apcWrite
	var b64 strings.Builder
	w, h := 0, 0
	inImage := false

	for {
		i := strings.Index(s, "\x1b_G")
		if i < 0 {
			break
		}
		s = s[i+3:]
		j := strings.Index(s, "\x1b\\")
		if j < 0 {
			return out, fmt.Errorf("unterminated APC: %q", s)
		}
		body := s[:j]
		s = s[j+2:]

		semi := strings.IndexByte(body, ';')
		if semi < 0 {
			if strings.Contains(body, "a=d") {
				out.deletes++
			}
			continue
		}
		params, payload := body[:semi], body[semi+1:]
		if strings.Contains(params, "a=T") {
			if inImage {
				return out, fmt.Errorf("new image before previous image ended")
			}
			var ok bool
			if w, ok = parseIntParam(params, "s"); !ok {
				return out, fmt.Errorf("APC missing s=: %q", params)
			}
			if h, ok = parseIntParam(params, "v"); !ok {
				return out, fmt.Errorf("APC missing v=: %q", params)
			}
			inImage = true
		}
		if !inImage {
			return out, fmt.Errorf("payload without image header: %q", params)
		}
		b64.WriteString(payload)
		if !strings.Contains(params, "m=1") {
			compressed, err := base64.StdEncoding.DecodeString(b64.String())
			if err != nil {
				return out, fmt.Errorf("base64: %w", err)
			}
			zr, err := zlib.NewReader(bytes.NewReader(compressed))
			if err != nil {
				return out, fmt.Errorf("zlib: %w", err)
			}
			raw, err := io.ReadAll(zr)
			_ = zr.Close()
			if err != nil {
				return out, fmt.Errorf("inflate: %w", err)
			}
			if len(raw) != w*h*4 {
				return out, fmt.Errorf("raw RGBA = %d bytes, want %d for %dx%d", len(raw), w*h*4, w, h)
			}
			out.places = append(out.places, apcImage{w: w, h: h, rgba: raw})
			b64.Reset()
			inImage = false
		}
	}
	if inImage {
		return out, fmt.Errorf("image payload missing final chunk")
	}
	return out, nil
}

type pixelCompare struct {
	pixels      int
	exactPixels int
	maxDelta    int
	badChannels int
	delta1      int
	samples     []string
}

func compareRGBAPixels(ts, goImg apcImage, label string) (pixelCompare, error) {
	res := pixelCompare{}
	if ts.w != goImg.w || ts.h != goImg.h {
		return res, fmt.Errorf("%s: dimensions TS %dx%d, Go %dx%d", label, ts.w, ts.h, goImg.w, goImg.h)
	}
	if len(ts.rgba) != len(goImg.rgba) {
		return res, fmt.Errorf("%s: byte count TS %d, Go %d", label, len(ts.rgba), len(goImg.rgba))
	}
	res.pixels = len(ts.rgba) / 4
	for p := 0; p < res.pixels; p++ {
		exact := true
		for c := 0; c < 4; c++ {
			a := int(ts.rgba[p*4+c])
			b := int(goImg.rgba[p*4+c])
			d := a - b
			if d < 0 {
				d = -d
			}
			if d != 0 {
				exact = false
				res.badChannels++
				if d == 1 {
					res.delta1++
				}
				if d > res.maxDelta {
					res.maxDelta = d
				}
				if len(res.samples) < 5 {
					res.samples = append(res.samples, fmt.Sprintf("pixel %d ch %d: TS %d Go %d delta %d", p, c, a, b, d))
				}
			}
		}
		if exact {
			res.exactPixels++
		}
	}
	return res, nil
}

func decodeWrites(t *testing.T, label string, writes []string) ([]apcWrite, error) {
	t.Helper()
	out := make([]apcWrite, 0, len(writes))
	for i, w := range writes {
		parsed, err := parseAPCWrite(w)
		if err != nil {
			return nil, fmt.Errorf("%s write %d: %w", label, i, err)
		}
		out = append(out, parsed)
	}
	return out, nil
}

func TestKittyRGBA_PixelParityWithTS(t *testing.T) {
	if os.Getenv("LUMA_PARITY") != "1" {
		t.Skip("set LUMA_PARITY=1 to run the Bun-vs-Go Kitty RGBA pixel parity check")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bun := os.Getenv("LUMA_PARITY_BUN")
	if bun == "" {
		bun = filepath.Join(root, "node_modules", ".bin", "bun")
	}
	if _, err := os.Stat(bun); err != nil {
		t.Skipf("bun not available at %s: %v", bun, err)
	}

	cmd := exec.Command(bun, "run", "-")
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(kittyParityScript)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("bun pixel harness failed: %v\n%s", err, stderr.String())
	}
	var ts tsPixelOutput
	if err := json.Unmarshal(raw, &ts); err != nil {
		t.Fatalf("decode bun output: %v\n%s", err, string(raw[:min(len(raw), 400)]))
	}

	totalPixels, totalExact, maxDelta := 0, 0, 0
	addCompare := func(res pixelCompare, err error, label string) {
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%-34s pixels=%5d exact=%5d delta1=%4d maxDelta=%d", label, res.pixels, res.exactPixels, res.delta1, res.maxDelta)
		totalPixels += res.pixels
		totalExact += res.exactPixels
		if res.maxDelta > maxDelta {
			maxDelta = res.maxDelta
		}
		if res.maxDelta > 1 {
			t.Fatalf("%s: max channel delta %d exceeds 1: %v", label, res.maxDelta, res.samples)
		}
	}

	drawerMetrics := map[string]*pet.CellMetrics{
		"m8x16":  {CellPxW: 8, CellPxH: 16},
		"m10x20": {CellPxW: 10, CellPxH: 20},
	}
	for _, key := range []string{"m8x16", "m10x20"} {
		tsStage := ts.Drawer[key]
		goStage := goDrawerStage(drawerMetrics[key])
		label := "drawer." + key
		if tsStage.OpenWidth != goStage.OpenWidth || tsStage.OpenWidth != 27 {
			t.Fatalf("%s: open width TS %d Go %d, want 27", label, tsStage.OpenWidth, goStage.OpenWidth)
		}
		if tsStage.OpenStart != goStage.OpenStart || tsStage.OpenEnd != goStage.OpenEnd || len(tsStage.Writes) != len(goStage.Writes) {
			t.Fatalf("%s: stage boundaries TS (%d,%d,%d) Go (%d,%d,%d)", label, tsStage.OpenStart, tsStage.OpenEnd, len(tsStage.Writes), goStage.OpenStart, goStage.OpenEnd, len(goStage.Writes))
		}

		// Open drawer has no RGBA payload; the tab placement is deleted.
		tsOpen, err := decodeWrites(t, "TS open", tsStage.Writes[tsStage.OpenStart:tsStage.OpenEnd])
		if err != nil {
			t.Fatal(err)
		}
		goOpen, err := decodeWrites(t, "Go open", goStage.Writes[goStage.OpenStart:goStage.OpenEnd])
		if err != nil {
			t.Fatal(err)
		}
		if places := countPlaces(tsOpen); places != 0 || countPlaces(goOpen) != 0 {
			t.Fatalf("%s: open drawer emitted RGBA (TS %d, Go %d)", label, places, countPlaces(goOpen))
		}
		if deletes(tsOpen) != deletes(goOpen) {
			t.Fatalf("%s: open delete count TS %d Go %d", label, deletes(tsOpen), deletes(goOpen))
		}
		t.Logf("%s open: writes TS %d Go %d, deletes TS %d Go %d", label, len(tsOpen), len(goOpen), deletes(tsOpen), deletes(goOpen))

		for _, span := range []struct {
			name       string
			start, end int
		}{
			{"closed-before", 0, tsStage.OpenStart},
			{"closed-after", tsStage.OpenEnd, len(tsStage.Writes)},
		} {
			tsW, err := decodeWrites(t, "TS "+span.name, tsStage.Writes[span.start:span.end])
			if err != nil {
				t.Fatal(err)
			}
			goW, err := decodeWrites(t, "Go "+span.name, goStage.Writes[span.start:span.end])
			if err != nil {
				t.Fatal(err)
			}
			tsPlaces := countPlaces(tsW)
			goPlaces := countPlaces(goW)
			if tsPlaces != goPlaces || tsPlaces == 0 {
				t.Fatalf("%s %s: place count TS %d Go %d", label, span.name, tsPlaces, goPlaces)
			}
			tsImgs := allImages(tsW)
			goImgs := allImages(goW)
			for i := range tsImgs {
				res, err := compareRGBAPixels(tsImgs[i], goImgs[i], fmt.Sprintf("%s %s #%d", label, span.name, i))
				addCompare(res, err, fmt.Sprintf("drawer.%s.%s.%d", key, span.name, i))
			}
		}
	}

	petOrder := []string{"sit_idle", "walk_right", "run_right", "ghost_sit_idle", "ghost_walk_right", "ghost_run_right"}
	goPetStates := goKittyPetStates()
	for _, key := range petOrder {
		tsWrites, ok := ts.Pet[key]
		if !ok {
			t.Fatalf("TS pet output missing %s", key)
		}
		state := goPetStates[key]
		rec := &seqRecorder{}
		r := pet.NewKittyPetRenderer(rec)
		if !r.RenderToSize(80, 24, testSurface(80, 24), state, 22, 3, nil) {
			t.Fatalf("Go pet render %s returned false", key)
		}
		if len(tsWrites) != 1 || len(rec.writes) != 1 {
			t.Fatalf("pet %s: writes TS %d Go %d, want 1", key, len(tsWrites), len(rec.writes))
		}
		tsDecoded, err := parseAPCWrite(tsWrites[0])
		if err != nil {
			t.Fatalf("TS pet %s: %v", key, err)
		}
		goDecoded, err := parseAPCWrite(rec.writes[0])
		if err != nil {
			t.Fatalf("Go pet %s: %v", key, err)
		}
		if len(tsDecoded.places) != 1 || len(goDecoded.places) != 1 {
			t.Fatalf("pet %s: place count TS %d Go %d", key, len(tsDecoded.places), len(goDecoded.places))
		}
		res, err := compareRGBAPixels(tsDecoded.places[0], goDecoded.places[0], "pet "+key)
		addCompare(res, err, "pet."+key)
	}

	for _, key := range []string{"small", "chunked"} {
		tsWrites, ok := ts.Overlay[key]
		if !ok {
			t.Fatalf("TS overlay output missing %s", key)
		}
		w, h, cellCols, cellRows, col, row := 8, 8, 2, 2, 1, 2
		if key == "chunked" {
			w, h, cellCols, cellRows, col, row = 100, 100, 5, 5, 0, 0
		}
		expected := deterministicRGBA(w, h)
		rec := &seqRecorder{}
		o := pet.NewKittyOverlay(pet.KittyOverlayOptions{ImageID: 12345, PlacementID: 7, ZIndex: 1, Writer: rec})
		o.PlaceRGBA(col, row, cellCols, cellRows, w, h, expected)
		if len(tsWrites) != 1 || len(rec.writes) != 1 {
			t.Fatalf("overlay %s: writes TS %d Go %d", key, len(tsWrites), len(rec.writes))
		}
		tsDecoded, err := parseAPCWrite(tsWrites[0])
		if err != nil {
			t.Fatalf("TS overlay %s: %v", key, err)
		}
		goDecoded, err := parseAPCWrite(rec.writes[0])
		if err != nil {
			t.Fatalf("Go overlay %s: %v", key, err)
		}
		if len(tsDecoded.places) != 1 || len(goDecoded.places) != 1 {
			t.Fatalf("overlay %s: place count TS %d Go %d", key, len(tsDecoded.places), len(goDecoded.places))
		}
		if !bytes.Equal(tsDecoded.places[0].rgba, expected) || !bytes.Equal(goDecoded.places[0].rgba, expected) {
			t.Fatalf("overlay %s: decoded payload does not equal the input RGBA", key)
		}
		res, err := compareRGBAPixels(tsDecoded.places[0], goDecoded.places[0], "overlay "+key)
		addCompare(res, err, "overlay."+key)
	}

	t.Logf("TOTAL kitty pixels=%d exact=%d maxDelta=%d", totalPixels, totalExact, maxDelta)
	if totalExact != totalPixels {
		t.Logf("non-exact pixels=%d (all within delta 1)", totalPixels-totalExact)
	}
}

func countPlaces(w []apcWrite) int {
	n := 0
	for _, x := range w {
		n += len(x.places)
	}
	return n
}

func deletes(w []apcWrite) int {
	n := 0
	for _, x := range w {
		n += x.deletes
	}
	return n
}

func allImages(w []apcWrite) []apcImage {
	var out []apcImage
	for _, x := range w {
		out = append(out, x.places...)
	}
	return out
}

func goDrawerStage(metrics *pet.CellMetrics) tsDrawerStage {
	buf := art.NewBuffer(80, 24)
	surface := art.NewHybridSurface(80, 24)
	surface.FillBgGradientY(art.RGB{20, 30, 40}, art.RGB{40, 50, 60})
	rec := &seqRecorder{}
	d := NewSlotDrawer(rec)
	opts := DrawerRenderOptions{
		Slots: testSlots(), Messages: core.GetMessages(core.LanguageZh), ActiveSlot: 0, DrawerCursor: 2,
		UnseenCompleted: map[int]struct{}{3: {}}, Time: 1, DT: .016, TopY: 1, BottomY: 23,
		KittyGraphics: true, CellMetrics: metrics,
	}
	d.Render(buf, surface, withOpen(opts, false))
	openStart := len(rec.writes)
	for i := 0; i < 30; i++ {
		d.Render(buf, surface, withOpenDT(opts, true, .08))
	}
	openWidth := d.GetCurrentWidth()
	openEnd := len(rec.writes)
	for i := 0; i < 40; i++ {
		d.Render(buf, surface, withOpenDT(opts, false, .08))
	}
	return tsDrawerStage{Writes: rec.writes, OpenWidth: openWidth, OpenStart: openStart, OpenEnd: openEnd}
}

func withOpen(o DrawerRenderOptions, open bool) DrawerRenderOptions {
	o.IsOpen = open
	return o
}

func withOpenDT(o DrawerRenderOptions, open bool, dt float64) DrawerRenderOptions {
	o.IsOpen = open
	o.DT = dt
	return o
}

func goKittyPetStates() map[string]pet.PetRenderState {
	base := func(coat core.CatCoat, action core.CatAction, x float64, facing int, t float64) pet.PetRenderState {
		return pet.PetRenderState{
			Coat: coat, Action: action, ActionElapsed: 0, X: x, Facing: facing,
			Time: t, IsBlinking: false, Particles: nil, Bug: nil,
		}
	}
	return map[string]pet.PetRenderState{
		"sit_idle":         base("calico", "sit_idle", 10.0, 1, 0.3),
		"walk_right":       base("calico", "walk_right", 12.4, 1, 0.25),
		"run_right":        base("calico", "run_right", 8.0, -1, 0.2),
		"ghost_sit_idle":   base("ghost", "sit_idle", 10.0, 1, 0.3),
		"ghost_walk_right": base("ghost", "walk_right", 12.4, 1, 0.25),
		"ghost_run_right":  base("ghost", "run_right", 8.0, -1, 0.2),
	}
}

func deterministicRGBA(w, h int) []byte {
	out := make([]byte, w*h*4)
	s := uint32(0x12345678)
	for i := range out {
		s ^= s << 13
		s ^= s >> 17
		s ^= s << 5
		out[i] = byte(s)
	}
	return out
}
