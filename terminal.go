package main

import (
	"bytes"
	"math"
	"os"
	"strings"

	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/pet"
)

const (
	// Kitty Graphics Protocol 1x1 RGB query (id=31); terminals supporting Kitty Graphics reply with OK.
	kittyProbeID  = 31
	kittyProbeSeq = "\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\"
	// XTWINOPS query for terminal character cell size in pixels (CSI 16 t).
	cellSizeQuerySeq = "\x1b[16t"
	// DEC private mode 2027 (Unicode core / grapheme clustering).
	graphemeClusteringEnableSeq  = "\x1b[?2027h"
	graphemeClusteringDisableSeq = "\x1b[?2027l"
)

// ensureTrueColorEnv sets COLORTERM=truecolor when running under Kitty or 256color terminals
// if COLORTERM is not already set, matching src/index.ts.
func ensureTrueColorEnv() {
	term := os.Getenv("TERM")
	if os.Getenv("KITTY_WINDOW_ID") != "" || strings.Contains(term, "kitty") || strings.Contains(term, "256color") {
		if os.Getenv("COLORTERM") == "" {
			_ = os.Setenv("COLORTERM", "truecolor")
		}
	}
}

// detectKittyEnv reports whether environment variables indicate a Kitty-compatible terminal.
func detectKittyEnv(getenv func(string) string) bool {
	if getenv == nil {
		getenv = os.Getenv
	}
	if getenv("KITTY_WINDOW_ID") != "" {
		return true
	}
	return strings.Contains(strings.ToLower(getenv("TERM")), "kitty")
}

// kittyGraphicsSupportedFromEvent interprets a Kitty Graphics protocol response event.
func kittyGraphicsSupportedFromEvent(ev uv.KittyGraphicsEvent) bool {
	return ev.Options.ID == kittyProbeID && string(ev.Payload) == "OK"
}

// cellMetricsFromWinsize derives pixel cell metrics from an Ultraviolet Winsize struct.
func cellMetricsFromWinsize(ws *uv.Winsize) *pet.CellMetrics {
	if ws == nil || ws.Col == 0 || ws.Row == 0 || ws.Xpixel == 0 || ws.Ypixel == 0 {
		return nil
	}
	return cellMetricsFromPixelSize(int(ws.Xpixel), int(ws.Ypixel), int(ws.Col), int(ws.Row))
}

// cellMetricsFromPixelSize derives pixel cell metrics from total terminal pixel dimensions.
func cellMetricsFromPixelSize(pxW, pxH, cols, rows int) *pet.CellMetrics {
	if pxW <= 0 || pxH <= 0 || cols <= 0 || rows <= 0 {
		return nil
	}
	cellPxW := int(math.Round(float64(pxW) / float64(cols)))
	cellPxH := int(math.Round(float64(pxH) / float64(rows)))
	if cellPxW <= 0 || cellPxH <= 0 {
		return nil
	}
	return &pet.CellMetrics{
		CellPxW: cellPxW,
		CellPxH: cellPxH,
	}
}

// cellMetricsFromCellSize converts a direct cell pixel size report into pet.CellMetrics.
func cellMetricsFromCellSize(cellW, cellH int) *pet.CellMetrics {
	if cellW <= 0 || cellH <= 0 {
		return nil
	}
	return &pet.CellMetrics{
		CellPxW: cellW,
		CellPxH: cellH,
	}
}

// terminalSession manages the live Charm Ultraviolet terminal, screen, capability probes,
// sequenced cell + Kitty APC flushing, and idempotent restoration on exit.
type terminalSession struct {
	term   *uv.Terminal
	scr    *uv.TerminalScreen
	fw     *art.FrameWriter
	closed bool
}

func openTerminalSession() (*terminalSession, int, int, *pet.CellMetrics, error) {
	ensureTrueColorEnv()

	term := uv.DefaultTerminal()
	scr := term.Screen()
	scr.SetSynchronizedUpdates(true)

	profile := colorprofile.Detect(os.Stdout, os.Environ())
	ct := strings.ToLower(os.Getenv("COLORTERM"))
	if ct == "truecolor" || ct == "24bit" {
		profile = colorprofile.TrueColor
		scr.SetColorProfile(colorprofile.TrueColor)
	}

	var fw *art.FrameWriter
	if profile == colorprofile.TrueColor {
		fw = art.NewFrameWriter()
	}

	if err := term.Start(); err != nil {
		return nil, 0, 0, nil, err
	}

	// Enable screen and input modes after term.Start() so Restore() does not emit duplicates
	// (such as ?1049h twice).
	scr.EnterAltScreen()
	scr.HideCursor()
	_, _ = scr.WriteString(graphemeClusteringEnableSeq)
	scr.EnableBracketedPaste()
	scr.SetMouseMode(uv.MouseModeMotion)
	scr.SetMouseEncoding(uv.MouseEncodingSGR)

	// Request Kitty Keyboard Protocol repeat/disambiguation reporting where supported.
	scr.SetKeyboardEnhancements(&uv.KeyboardEnhancements{
		DisambiguateEscapeCodes: true,
		ReportEventTypes:        true,
	})

	cols, rows, err := term.GetSize()
	if err != nil || cols <= 0 || rows <= 0 {
		cols, rows = 80, 24
	}
	if fw == nil {
		scr.Resize(cols, rows)
	}
	// Flush alt-screen, cursor hide, input modes, and keyboard enhancements before sending direct probes.
	_ = scr.Flush()

	var metrics *pet.CellMetrics
	if ws, wsErr := term.GetWinsize(); wsErr == nil {
		metrics = cellMetricsFromWinsize(ws)
	}

	sess := &terminalSession{
		term: term,
		scr:  scr,
		fw:   fw,
	}

	// Actively probe Kitty Graphics support; term.Write writes directly (unbuffered) to the TTY.
	_, _ = term.Write([]byte(kittyProbeSeq))
	if metrics == nil {
		_, _ = term.Write([]byte(cellSizeQuerySeq))
	}

	return sess, cols, rows, metrics, nil
}

func (s *terminalSession) Events() <-chan uv.Event {
	return s.term.Events()
}

func (s *terminalSession) Resize(cols, rows int) *pet.CellMetrics {
	if cols > 0 && rows > 0 {
		if s.fw != nil {
			s.fw.Invalidate()
		} else {
			s.scr.Resize(cols, rows)
		}
	}
	if ws, err := s.term.GetWinsize(); err == nil {
		return cellMetricsFromWinsize(ws)
	}
	return nil
}

// FlushFrame diffs and flushes the cell framebuffer first, then emits any queued Kitty APC
// sequences so z=1 graphics layer cleanly over the updated cells without interleaving.
func (s *terminalSession) FlushFrame(buf *art.Buffer, kittyBuf *bytes.Buffer) error {
	if s.fw != nil {
		var extra []byte
		if kittyBuf != nil && kittyBuf.Len() > 0 {
			extra = kittyBuf.Bytes()
		}
		err := s.fw.WriteFrame(s.term, buf, extra)
		if kittyBuf != nil && kittyBuf.Len() > 0 {
			kittyBuf.Reset()
		}
		return err
	}
	if buf != nil {
		if err := buf.RenderTo(s.scr); err != nil {
			return err
		}
	}
	if kittyBuf != nil && kittyBuf.Len() > 0 {
		_, err := s.term.Write(kittyBuf.Bytes())
		kittyBuf.Reset()
		if err != nil {
			return err
		}
	}
	return nil
}

// FlushKitty writes any queued Kitty APC teardown sequences directly to the terminal.
func (s *terminalSession) FlushKitty(kittyBuf *bytes.Buffer) {
	if kittyBuf != nil && kittyBuf.Len() > 0 {
		_, _ = s.term.Write(kittyBuf.Bytes())
		kittyBuf.Reset()
	}
}

// Close restores the real terminal state (deletes Kitty overlays, disables mouse/paste/grapheme modes,
// resets keyboard enhancements, shows cursor, exits alt screen, flushes, and stops the Ultraviolet
// terminal). Safe to call repeatedly.
func (s *terminalSession) Close(kittyBuf *bytes.Buffer) error {
	if s == nil || s.closed {
		return nil
	}
	s.closed = true
	s.FlushKitty(kittyBuf)
	if s.fw != nil {
		_, _ = s.scr.WriteString("\x1b[0m")
	}
	s.scr.SetMouseMode(uv.MouseModeNone)
	s.scr.SetMouseEncoding(uv.MouseEncodingLegacy)
	s.scr.DisableBracketedPaste()
	_, _ = s.scr.WriteString(graphemeClusteringDisableSeq)
	s.scr.SetKeyboardEnhancements(nil)
	s.scr.ShowCursor()
	s.scr.ExitAltScreen()
	_ = s.scr.Flush()
	return s.term.Stop()
}
