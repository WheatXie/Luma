package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
)

// AppVersion is Luma's CLI version string, matching package.json.
const AppVersion = "2.0.0"

const helpText = `✦  L U M A  ✦  —  Let time glow.
A pixel-art terminal timer with living scenes, cozy companions, and multiple focus sessions.

Usage:
  luma                 Launch the interactive terminal timer
  luma -v, --version   Show version number
  luma -h, --help      Show this help message

Shortcuts inside Luma:
  Space   Start / Pause        Tab   Open / Close 6-slot drawer
  1-6     Switch timer slot    M     Focus / Flow mode & duration
  B       Switch pixel scene   K     Switch cat coat
  A       Sound chime          L     English / 简体中文
  S       Daily & weekly stats ?     All shortcuts   Q  Quit`

// runCLI handles non-interactive CLI flags (-v/--version, -h/--help).
// It returns handled=true when the process should exit with exitCode without launching the TUI.
func runCLI(args []string, stdout io.Writer) (handled bool, exitCode int) {
	if slices.Contains(args, "-v") || slices.Contains(args, "--version") {
		_, _ = fmt.Fprintf(stdout, "luma %s\n", AppVersion)
		return true, 0
	}
	if slices.Contains(args, "-h") || slices.Contains(args, "--help") {
		_, _ = fmt.Fprintln(stdout, helpText)
		return true, 0
	}
	return false, 0
}

func runInteractive() error {
	sess, cols, rows, metrics, err := openTerminalSession()
	if err != nil {
		return err
	}

	app := NewApp(AppOptions{
		Cols:          cols,
		Rows:          rows,
		KittyGraphics: detectKittyEnv(os.Getenv),
		CellMetrics:   metrics,
	})

	var shutdownPersistErr error
	cleanup := func() {
		shutdownPersistErr = app.Shutdown()
		_ = sess.Close(app.KittyBuffer())
	}
	defer cleanup()

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	frameTicker := time.NewTicker(targetFrameInterval)
	defer frameTicker.Stop()

	saveTicker := time.NewTicker(autoPersistInterval)
	defer saveTicker.Stop()

	// Paint the initial frame immediately so the terminal is populated on launch.
	lastFrame := time.Now()
	if app.Step(targetFrameInterval.Seconds()) {
		if err := sess.FlushFrame(app.Buffer(), app.KittyBuffer()); err != nil {
			return err
		}
	}

	events := sess.Events()

	for !app.ShouldQuit() {
		select {
		case <-sigCh:
			app.RequestQuit()

		case ev, ok := <-events:
			if !ok {
				app.RequestQuit()
				continue
			}
			handleTerminalEvent(app, sess, ev)

		case <-saveTicker.C:
			_ = app.PersistCheckpoint(true)

		case now := <-frameTicker.C:
			_ = app.CheckPendingPersist()
			dt := now.Sub(lastFrame).Seconds()
			lastFrame = now
			if app.Step(dt) {
				if err := sess.FlushFrame(app.Buffer(), app.KittyBuffer()); err != nil {
					return err
				}
			}
		}
	}

	cleanup()
	return shutdownPersistErr
}

func handleTerminalEvent(app *App, sess *terminalSession, ev uv.Event) {
	switch e := ev.(type) {
	case uv.KeyPressEvent:
		app.HandleKey(uv.Key(e))
	case uv.PasteEvent:
		app.HandlePaste(e.Content)
	case uv.WindowSizeEvent:
		app.HandleResize(e.Width, e.Height)
		if metrics := sess.Resize(e.Width, e.Height); metrics != nil {
			app.SetCellMetrics(metrics)
		}
	case uv.PixelSizeEvent:
		if metrics := cellMetricsFromPixelSize(e.Width, e.Height, app.cols, app.rows); metrics != nil {
			app.SetCellMetrics(metrics)
		}
	case uv.CellSizeEvent:
		if metrics := cellMetricsFromCellSize(e.Width, e.Height); metrics != nil {
			app.SetCellMetrics(metrics)
		}
	case uv.KittyGraphicsEvent:
		if kittyGraphicsSupportedFromEvent(e) {
			app.SetKittyGraphics(true)
		}
	case uv.MultiEvent:
		for _, sub := range e {
			handleTerminalEvent(app, sess, sub)
			if app.ShouldQuit() {
				return
			}
		}
	}
}

func main() {
	if handled, code := runCLI(os.Args[1:], os.Stdout); handled {
		os.Exit(code)
	}
	if err := runInteractive(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Luma fatal error: %v\n", err)
		os.Exit(1)
	}
}
