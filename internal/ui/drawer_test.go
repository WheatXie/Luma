package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
)

func drawerFrame(g goldenFrame, slots []*core.TimerSlot) (*art.Buffer, *art.HybridSurface) {
	buf := testBuffer(g.Cols, g.Rows)
	surface := testSurface(g.Cols, g.Rows)
	NewSlotDrawer(nil).Render(buf, surface, DrawerRenderOptions{
		Slots:           slots,
		Messages:        core.GetMessages(g.Lang),
		ActiveSlot:      0,
		DrawerCursor:    2,
		IsOpen:          true,
		UnseenCompleted: map[int]struct{}{3: {}},
		Time:            1,
		DT:              .016,
		TopY:            1,
		BottomY:         g.Rows - 1,
	})
	return buf, surface
}

func TestDrawerExpandedLayoutParity(t *testing.T) {
	cases := []struct {
		name string
		g    goldenFrame
		want int
	}{
		{"80x24 zh", drawer80x24Zh, 27},
		{"80x24 en", drawer80x24En, 27},
		{"120x40 zh", drawer120x40Zh, 27},
		{"30x22 zh", drawer30x22Zh, 24},
		{"50x18 en", drawer50x18En, 27},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buf := testBuffer(tc.g.Cols, tc.g.Rows)
			got := NewSlotDrawer(nil).Render(buf, testSurface(tc.g.Cols, tc.g.Rows), DrawerRenderOptions{
				Slots: testSlots(), Messages: core.GetMessages(tc.g.Lang), ActiveSlot: 0, DrawerCursor: 2,
				IsOpen: true, UnseenCompleted: map[int]struct{}{3: {}}, Time: 1, DT: .016,
				TopY: 1, BottomY: tc.g.Rows - 1,
			})
			if got != tc.want {
				t.Errorf("rendered width = %d, TS width = %d", got, tc.want)
			}
			checkGoldenRows(t, buf, tc.g)
		})
	}
}

func TestDrawerNilMessagesDefaultsToChinese(t *testing.T) {
	buf := testBuffer(80, 24)
	NewSlotDrawer(nil).Render(buf, testSurface(80, 24), DrawerRenderOptions{
		Slots: testSlots(), ActiveSlot: 0, DrawerCursor: 2, IsOpen: true,
		UnseenCompleted: map[int]struct{}{3: {}}, Time: 1, DT: .016, TopY: 1, BottomY: 23,
	})
	checkGoldenRows(t, buf, drawer80x24Zh)
}

func TestDrawerHeaderCJKAndEnglish(t *testing.T) {
	zh, _ := drawerFrame(drawer80x24Zh, testSlots())
	if got := rowText(zh, 3); !strings.Contains(got, "计时器") || !strings.Contains(got, "Tab 收起") {
		t.Fatalf("CJK header = %q", got)
	}
	en, _ := drawerFrame(drawer80x24En, testSlots())
	if got := rowText(en, 3); !strings.Contains(got, "Timers") || !strings.Contains(got, "Tab Close") {
		t.Fatalf("English header = %q", got)
	}
}

func TestDrawerCellColorsMatchTS(t *testing.T) {
	buf, _ := drawerFrame(drawer80x24Zh, testSlots())
	panel := rgb(24, 25, 38)
	active := rgb(30, 32, 51)
	checkCells(t, buf, []cellWant{
		{1, 2, "╭", rgb(67, 71, 102), panel},
		{1, 3, "│", rgb(67, 71, 102), panel},
		{4, 3, "计", rgb(194, 204, 232), panel},
		{6, 3, "时", rgb(194, 204, 232), panel},
		{22, 3, "收", rgb(132, 140, 173), panel},
		{2, 4, "─", rgb(43, 46, 69), panel},
		{2, 5, "▏", rgb(255, 158, 200), active},
		{3, 5, "1", rgb(244, 247, 255), active},
		{5, 5, "󰂽", rgb(255, 158, 200), active},
		{7, 5, "D", rgb(244, 247, 255), active},
		{25, 5, "⠏", rgb(253, 172, 208), active},
		{7, 6, "2", rgb(255, 158, 200), active},
		{22, 6, "专", rgb(132, 140, 173), active},
		{24, 6, "注", rgb(132, 140, 173), active},
		{3, 11, "4", rgb(132, 140, 173), panel},
		{5, 11, "󰏬", rgb(140, 242, 220), panel},
		{25, 11, "✓", rgb(166, 246, 200), panel},
		{5, 13, "·", rgb(54, 57, 84), panel},
		{7, 13, "空", rgb(132, 140, 173), panel},
		{4, 18, "E", rgb(194, 204, 232), panel},
		{10, 18, "编", rgb(132, 140, 173), panel},
		{20, 18, "C", rgb(194, 204, 232), panel},
		{1, 20, "╰", rgb(67, 71, 102), panel},
	})
}

func TestDrawerCursorCardBackground(t *testing.T) {
	// Row 2 is the drawer cursor, not the active slot: #24263b vs active #1e2033.
	buf, _ := drawerFrame(drawer80x24Zh, testSlots())
	checkCells(t, buf, []cellWant{
		{3, 9, "3", rgb(244, 247, 255), rgb(36, 38, 59)},
		{2, 9, "▏", rgb(166, 246, 200), rgb(36, 38, 59)},
		{3, 11, "4", rgb(132, 140, 173), rgb(24, 25, 38)},
	})
}

func TestDrawerHeightAndFooterThresholds(t *testing.T) {
	render := func(cols, rows, topY, bottomY int) *art.Buffer {
		buf := testBuffer(cols, rows)
		NewSlotDrawer(nil).Render(buf, testSurface(cols, rows), DrawerRenderOptions{
			Slots: testSlots(), Messages: core.GetMessages(core.LanguageZh), ActiveSlot: 0, DrawerCursor: 0,
			IsOpen: true, UnseenCompleted: map[int]struct{}{}, Time: 1, DT: .016, TopY: topY, BottomY: bottomY,
		})
		return buf
	}

	// 26 avail rows: 3-line cards with separators, 3 footer rows.
	tall := render(100, 30, 1, 27)
	if !strings.Contains(rowText(tall, 7), "────") {
		t.Fatalf("availH 26 should draw a separator under the first 3-line card: %q", rowText(tall, 7))
	}
	rows := make([]string, 30)
	for i := range rows {
		rows[i] = rowText(tall, i)
	}
	if !strings.Contains(strings.Join(rows, "\n"), "X 重置") || !strings.Contains(strings.Join(rows, "\n"), "D 删除") {
		t.Fatalf("availH 26 should show the 3-row footer:\n%s", strings.Join(rows, "\n"))
	}

	// 25 avail rows: 2-line cards (no separators) but still 3 footer rows.
	short := render(100, 30, 1, 26)
	if strings.Contains(rowText(short, 7), "────") {
		t.Fatalf("availH 25 should use 2-line cards without separators: %q", rowText(short, 7))
	}

	// 20-21 avail rows: divider + one centered Edit hint.
	for _, avail := range []int{20, 21} {
		buf := render(100, 32, 1, 1+avail)
		joined := ""
		for y := 0; y < 32; y++ {
			joined += rowText(buf, y) + "\n"
		}
		if !strings.Contains(joined, "Enter 编辑") || strings.Contains(joined, "X 重置") {
			t.Fatalf("availH %d footer mismatch:\n%s", avail, joined)
		}
	}

	// 19 or less: no footer rows.
	buf := render(100, 30, 1, 20)
	joined := ""
	for y := 0; y < 30; y++ {
		joined += rowText(buf, y) + "\n"
	}
	if strings.Contains(joined, "Enter 编辑") {
		t.Fatalf("availH 19 should not draw a footer:\n%s", joined)
	}
}

func TestDrawerCollapsedFallbackParity(t *testing.T) {
	cases := []struct {
		name string
		g    goldenFrame
	}{
		{"80x24 zh", collapsed80x24Zh},
		{"20x10 zh", collapsed20x10Zh},
		{"40x20 zh", collapsed40x20Zh},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buf := testBuffer(tc.g.Cols, tc.g.Rows)
			d := NewSlotDrawer(nil)
			got := d.Render(buf, testSurface(tc.g.Cols, tc.g.Rows), DrawerRenderOptions{
				Slots: testCollapsedSlots(), Messages: core.GetMessages(tc.g.Lang), ActiveSlot: 0,
				IsOpen: false, UnseenCompleted: map[int]struct{}{2: {}}, Time: 1, DT: .016,
				TopY: 1, BottomY: tc.g.Rows - 1, KittyGraphics: false,
			})
			if got != 0 || d.GetCurrentWidth() != 0 {
				t.Fatalf("collapsed width = %d / spring %d, want 0", got, d.GetCurrentWidth())
			}
			checkGoldenRows(t, buf, tc.g)
		})
	}

	buf := testBuffer(80, 24)
	d := NewSlotDrawer(nil)
	d.Render(buf, testSurface(80, 24), DrawerRenderOptions{
		Slots: testCollapsedSlots(), Messages: core.GetMessages(core.LanguageZh), IsOpen: false,
		Time: 1, DT: .016, TopY: 1, BottomY: 23, KittyGraphics: false,
	})
	checkCells(t, buf, []cellWant{
		{0, 9, "─", rgb(67, 71, 102), rgb(24, 25, 38)},
		{1, 9, "╮", rgb(67, 71, 102), rgb(28, 38, 48)},
		{0, 10, "›", rgb(138, 214, 255), rgb(24, 25, 38)},
		{1, 10, "│", rgb(67, 71, 102), rgb(24, 25, 38)},
		{0, 15, "─", rgb(67, 71, 102), rgb(24, 25, 38)},
		{1, 15, "╯", rgb(67, 71, 102), rgb(33, 43, 53)},
	})
}

func TestDrawerCollapsedHideAndNil(t *testing.T) {
	if w := NewSlotDrawer(nil).Render(nil, nil, DrawerRenderOptions{}); w != 0 {
		t.Fatalf("nil buffer rendered width %d", w)
	}
	buf := testBuffer(80, 24)
	d := NewSlotDrawer(nil)
	d.Render(buf, testSurface(80, 24), DrawerRenderOptions{
		Slots: testCollapsedSlots(), Messages: core.GetMessages(core.LanguageZh), IsOpen: false,
		HideKittyTab: true, Time: 1, DT: .016, TopY: 1, BottomY: 23,
	})
	for y := 0; y < 24; y++ {
		if rowText(buf, y) != "" {
			t.Fatalf("hideKittyTab still drew row %d: %q", y, rowText(buf, y))
		}
	}
}

func TestDrawerWidthSpringOpening(t *testing.T) {
	buf := testBuffer(80, 24)
	surface := testSurface(80, 24)
	opts := DrawerRenderOptions{
		Slots: testSlots(), Messages: core.GetMessages(core.LanguageZh), IsOpen: true,
		Time: 1, DT: .016, TopY: 1, BottomY: 23,
	}
	d := NewSlotDrawer(nil)
	d.Render(buf, surface, DrawerRenderOptions{Slots: testSlots(), Messages: core.GetMessages(core.LanguageZh), IsOpen: false, DT: .016, TopY: 1, BottomY: 23})
	if d.GetCurrentWidth() != 0 {
		t.Fatalf("closed initial width = %d", d.GetCurrentWidth())
	}
	prev := 0
	for i := 0; i < 240; i++ {
		d.Render(buf, surface, opts)
		w := d.GetCurrentWidth()
		if w < prev {
			t.Fatalf("spring width decreased from %d to %d at frame %d", prev, w, i)
		}
		prev = w
	}
	if prev != 27 {
		t.Fatalf("spring did not settle at 27, got %d", prev)
	}

	// A fresh drawer snaps open on its first frame.
	fresh := NewSlotDrawer(nil)
	if w := fresh.Render(buf, surface, opts); w != 27 || fresh.GetCurrentWidth() != 27 {
		t.Fatalf("first open frame width = %d/%d, want snap to 27", w, fresh.GetCurrentWidth())
	}
}

func kittyOpts(rows int, unseen map[int]struct{}) DrawerRenderOptions {
	return DrawerRenderOptions{
		Slots: testCollapsedSlots(), Messages: core.GetMessages(core.LanguageZh), ActiveSlot: 0,
		IsOpen: false, UnseenCompleted: unseen, Time: 1, DT: .016,
		TopY: 1, BottomY: rows - 1, KittyGraphics: true,
	}
}

func TestDrawerKittyTabIDPlacementAndSignatureReuse(t *testing.T) {
	var out bytes.Buffer
	buf := testBuffer(80, 24)
	d := NewSlotDrawer(&out)
	opts := kittyOpts(24, nil)
	d.Render(buf, testSurface(80, 24), opts)
	if out.Len() == 0 {
		t.Fatal("kitty collapsed tab emitted nothing")
	}
	seq := out.String()
	for _, want := range []string{
		"\x1b7\x1b[10;1H",
		"\x1b_Ga=T,f=32,o=z,s=36,v=224,i=90012,p=2,c=2,r=7,C=1,z=1,q=2;",
	} {
		if !strings.Contains(seq, want) {
			t.Fatalf("kitty APC missing %q", want)
		}
	}
	if !d.tabOverlay.IsVisible() {
		t.Fatal("kitty tab should be visible after placement")
	}

	// Identical state must not re-upload (0 bytes steady state).
	before := out.Len()
	d.Render(buf, testSurface(80, 24), opts)
	if out.Len() != before {
		t.Fatalf("unchanged kitty frame wrote %d extra bytes", out.Len()-before)
	}

	// Changing the active slot invalidates the signature.
	opts.ActiveSlot = 2
	d.Render(buf, testSurface(80, 24), opts)
	if out.Len() == before {
		t.Fatal("active slot change did not refresh the kitty tab")
	}
	if !strings.Contains(out.String()[before:], "i=90012,p=2") {
		t.Fatal("refreshed tab lost its image/placement ids")
	}
}

func TestDrawerKittyTabCellMetrics(t *testing.T) {
	var out bytes.Buffer
	d := NewSlotDrawer(&out)
	opts := kittyOpts(24, nil)
	opts.CellMetrics = &pet.CellMetrics{CellPxW: 10, CellPxH: 20}
	d.Render(testBuffer(80, 24), testSurface(80, 24), opts)
	// pixelWidth 20 -> scale 2, pixelHeight 140 -> 280.
	if !strings.Contains(out.String(), "s=40,v=280,i=90012,p=2,c=2,r=7") {
		t.Fatalf("metrics-scaled APC wrong: %.160q", out.String())
	}
}

func TestDrawerKittyTabUnseenOrbPhase(t *testing.T) {
	var out bytes.Buffer
	d := NewSlotDrawer(&out)
	buf := testBuffer(80, 24)
	surface := testSurface(80, 24)
	opts := kittyOpts(24, map[int]struct{}{2: {}})
	opts.Time = 1.0
	d.Render(buf, surface, opts)
	first := out.Len()
	opts.Time = 1.2 // floor(1.2*6)=7, orb phase changed
	d.Render(buf, surface, opts)
	if out.Len() == first {
		t.Fatal("unseen orb phase change did not refresh kitty tab")
	}
}

func TestDrawerKittyTabHideAndDispose(t *testing.T) {
	var out bytes.Buffer
	d := NewSlotDrawer(&out)
	buf := testBuffer(80, 24)
	surface := testSurface(80, 24)
	opts := kittyOpts(24, nil)
	d.Render(buf, surface, opts)
	if !strings.Contains(out.String(), "i=90012") {
		t.Fatal("initial placement missing")
	}
	before := out.Len()
	d.HideKittyTab()
	if d.tabOverlay.IsVisible() {
		t.Fatal("tab still visible after HideKittyTab")
	}
	if got := out.String()[before:]; got != "\x1b_Ga=d,d=I,i=90012,q=2\x1b\\" {
		t.Fatalf("delete APC = %q", got)
	}

	// Rendering after hide re-places the tab.
	d.Render(buf, surface, opts)
	if !d.tabOverlay.IsVisible() {
		t.Fatal("tab not re-placed after hide")
	}

	before = out.Len()
	d.Dispose()
	if got := out.String()[before:]; got != "\x1b_Ga=d,d=I,i=90012,q=2\x1b\\" {
		t.Fatalf("dispose APC = %q", got)
	}
	if d.tabOverlay.IsVisible() {
		t.Fatal("tab visible after Dispose")
	}
	before = out.Len()
	d.Dispose()
	if out.Len() != before {
		t.Fatal("second Dispose wrote bytes")
	}

	// Disposed drawers fall back to box drawing even when Kitty is enabled.
	fallback := testBuffer(80, 24)
	d.Render(fallback, surface, opts)
	checkCells(t, fallback, []cellWant{
		{0, 9, "─", rgb(67, 71, 102), rgb(24, 25, 38)},
		{1, 9, "╮", rgb(67, 71, 102), rgb(28, 38, 48)},
		{0, 10, "›", rgb(138, 214, 255), rgb(24, 25, 38)},
	})
}

func TestDrawerSlotDisplayTime(t *testing.T) {
	cases := []struct {
		slot *core.TimerSlot
		want string
	}{
		{&core.TimerSlot{Mode: core.TimerModeCountdown, TargetSeconds: 1500, ElapsedSeconds: 300}, "20:00"},
		{&core.TimerSlot{Mode: core.TimerModeCountdown, TargetSeconds: 60, ElapsedSeconds: 90}, "00:00"},
		{&core.TimerSlot{Mode: core.TimerModeFlow, ElapsedSeconds: 754}, "12:34"},
		{&core.TimerSlot{Mode: core.TimerModeFlow, ElapsedSeconds: 3723}, "01:02:03"},
	}
	for _, tc := range cases {
		if got := getSlotDisplayTime(tc.slot); got != tc.want {
			t.Errorf("getSlotDisplayTime(%+v) = %q, want %q", tc.slot, got, tc.want)
		}
	}
}
