package core

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	chimeSampleRate    = 44100
	chimeChannels      = 1
	chimeBitsPerSample = 16
)

// ChimeOrder lists all completion chime presets in canonical selection order.
var ChimeOrder = []ChimeID{
	ChimeCrystal,
	ChimeMarimba,
	ChimeChime,
	ChimePulse,
	ChimeMute,
}

// AudioPlayer is the seam for playing a synthesized audio file on the host platform.
type AudioPlayer interface {
	PlayFile(filePath string) error
}

// ChimePlayer is the seam used by ClockEngine to trigger completion chimes.
type ChimePlayer interface {
	Play(id ChimeID) error
}

// MacAfplayAdapter plays WAV files via detached macOS `afplay`.
type MacAfplayAdapter struct {
	// Command overrides the executable name when non-empty (defaults to "afplay").
	Command string
}

// PlayFile launches afplay asynchronously without blocking or leaking zombie processes.
func (a *MacAfplayAdapter) PlayFile(filePath string) error {
	bin := a.Command
	if bin == "" {
		bin = "afplay"
	}
	cmd := exec.Command(bin, filePath)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}

type chimePartialSpec struct {
	ratio    float64
	amp      float64
	decayMul float64
}

type chimeToneSpec struct {
	freq        float64
	startSec    float64
	amp         float64
	attackSec   float64
	decayTauSec float64
	partials    []chimePartialSpec
}

type chimeRecipe struct {
	durationSec float64
	tones       []chimeToneSpec
}

var chimeRecipes = map[ChimeID]chimeRecipe{
	// Antigravity-inspired crisp, airy crystalline chime: E6 (1318.5Hz) -> B6 (1975.5Hz)
	ChimeCrystal: {
		durationSec: 0.72,
		tones: []chimeToneSpec{
			{
				freq:        1318.5,
				startSec:    0.0,
				amp:         0.48,
				attackSec:   0.004,
				decayTauSec: 0.17,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.22, decayMul: 1.6},
					{ratio: 3.004, amp: 0.09, decayMul: 2.4},
					{ratio: 4.01, amp: 0.04, decayMul: 3.2},
				},
			},
			{
				freq:        1975.5,
				startSec:    0.11,
				amp:         0.56,
				attackSec:   0.004,
				decayTauSec: 0.19,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.20, decayMul: 1.5},
					{ratio: 3.005, amp: 0.08, decayMul: 2.3},
					{ratio: 4.012, amp: 0.035, decayMul: 3.0},
				},
			},
		},
	},

	// Warm wooden marimba triad: C5 -> E5 -> G5
	ChimeMarimba: {
		durationSec: 0.78,
		tones: []chimeToneSpec{
			{
				freq:        523.25,
				startSec:    0.0,
				amp:         0.46,
				attackSec:   0.006,
				decayTauSec: 0.15,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.08, decayMul: 2.5},
					{ratio: 4.0, amp: 0.14, decayMul: 4.5},
				},
			},
			{
				freq:        659.25,
				startSec:    0.09,
				amp:         0.48,
				attackSec:   0.006,
				decayTauSec: 0.16,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.08, decayMul: 2.5},
					{ratio: 4.0, amp: 0.13, decayMul: 4.5},
				},
			},
			{
				freq:        783.99,
				startSec:    0.18,
				amp:         0.52,
				attackSec:   0.006,
				decayTauSec: 0.19,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.08, decayMul: 2.4},
					{ratio: 4.0, amp: 0.12, decayMul: 4.2},
				},
			},
		},
	},

	// Ethereal wind-chime arpeggio: A5 -> C#6 -> E6 -> A6
	ChimeChime: {
		durationSec: 0.96,
		tones: []chimeToneSpec{
			{
				freq:        880.0,
				startSec:    0.0,
				amp:         0.36,
				attackSec:   0.005,
				decayTauSec: 0.22,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.16, decayMul: 1.5},
					{ratio: 2.756, amp: 0.06, decayMul: 2.8},
				},
			},
			{
				freq:        1108.73,
				startSec:    0.085,
				amp:         0.38,
				attackSec:   0.005,
				decayTauSec: 0.22,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.16, decayMul: 1.5},
					{ratio: 2.756, amp: 0.06, decayMul: 2.8},
				},
			},
			{
				freq:        1318.51,
				startSec:    0.17,
				amp:         0.40,
				attackSec:   0.005,
				decayTauSec: 0.23,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.15, decayMul: 1.5},
					{ratio: 2.756, amp: 0.05, decayMul: 2.8},
				},
			},
			{
				freq:        1760.0,
				startSec:    0.255,
				amp:         0.45,
				attackSec:   0.005,
				decayTauSec: 0.25,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.15, decayMul: 1.4},
					{ratio: 2.756, amp: 0.05, decayMul: 2.6},
				},
			},
		},
	},

	// Clean minimalist synth ping: F#5 -> C#6
	ChimePulse: {
		durationSec: 0.62,
		tones: []chimeToneSpec{
			{
				freq:        739.99,
				startSec:    0.0,
				amp:         0.48,
				attackSec:   0.003,
				decayTauSec: 0.14,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.12, decayMul: 2.4},
				},
			},
			{
				freq:        1108.73,
				startSec:    0.10,
				amp:         0.56,
				attackSec:   0.003,
				decayTauSec: 0.18,
				partials: []chimePartialSpec{
					{ratio: 2.0, amp: 0.10, decayMul: 2.2},
				},
			},
		},
	},
}

// SynthesizeChimeWav synthesizes a 44.1kHz 16-bit mono PCM WAV buffer for the given chime preset.
func SynthesizeChimeWav(id ChimeID) ([]byte, error) {
	recipe, ok := chimeRecipes[id]
	if !ok {
		return nil, fmt.Errorf("unsupported chime preset: %q", id)
	}

	sampleCount := int(math.Ceil(recipe.durationSec * float64(chimeSampleRate)))
	floatSamples := make([]float64, sampleCount)

	for i := 0; i < sampleCount; i++ {
		t := float64(i) / float64(chimeSampleRate)
		sum := 0.0

		for _, tone := range recipe.tones {
			localT := t - tone.startSec
			if localT < 0 {
				continue
			}

			attack := 1.0
			if localT < tone.attackSec {
				attack = localT / tone.attackSec
			}
			env := attack * math.Exp(-localT/tone.decayTauSec)
			twoPiF := 2 * math.Pi * tone.freq

			wave := math.Sin(twoPiF*localT) * env
			for _, p := range tone.partials {
				pEnv := attack * math.Exp(-localT/(tone.decayTauSec/p.decayMul))
				wave += math.Sin(twoPiF*p.ratio*localT) * p.amp * pEnv
			}

			sum += wave * tone.amp
		}

		// Smooth 8ms tail fade-out so the buffer always ends cleanly at zero
		remainingSec := recipe.durationSec - t
		if remainingSec < 0.008 {
			scale := remainingSec / 0.008
			if scale < 0 {
				scale = 0
			}
			sum *= scale
		}

		floatSamples[i] = sum
	}

	// Peak-normalize safely to avoid clipping while preserving natural dynamics
	maxAbs := 0.0
	for i := 0; i < sampleCount; i++ {
		abs := math.Abs(floatSamples[i])
		if abs > maxAbs {
			maxAbs = abs
		}
	}
	gain := 1.0
	if maxAbs > 0.85 {
		gain = 0.85 / maxAbs
	}

	bytesPerSample := chimeBitsPerSample / 8
	dataByteLength := uint32(sampleCount * bytesPerSample)
	buf := make([]byte, 44+dataByteLength)

	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], 36+dataByteLength)
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16) // PCM fmt chunk size
	binary.LittleEndian.PutUint16(buf[20:22], 1)  // PCM format
	binary.LittleEndian.PutUint16(buf[22:24], chimeChannels)
	binary.LittleEndian.PutUint32(buf[24:28], chimeSampleRate)
	binary.LittleEndian.PutUint32(buf[28:32], uint32(chimeSampleRate*chimeChannels*bytesPerSample))
	binary.LittleEndian.PutUint16(buf[32:34], uint16(chimeChannels*bytesPerSample))
	binary.LittleEndian.PutUint16(buf[34:36], chimeBitsPerSample)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], dataByteLength)

	for i := 0; i < sampleCount; i++ {
		clamped := math.Max(-1, math.Min(1, floatSamples[i]*gain))
		var sample int16
		if clamped < 0 {
			// Match JS Math.round(clamped * 32768)
			sample = int16(math.Floor(clamped*32768 + 0.5))
		} else {
			sample = int16(math.Floor(clamped*32767 + 0.5))
		}
		binary.LittleEndian.PutUint16(buf[44+i*2:44+i*2+2], uint16(sample))
	}

	return buf, nil
}

// ChimeServiceOptions configures a ChimeService instance.
type ChimeServiceOptions struct {
	Player   AudioPlayer
	SoundDir string
	HomeDir  func() (string, error)
}

// ChimeService synthesizes, caches on disk, and plays completion chimes through an AudioPlayer seam.
type ChimeService struct {
	player           AudioPlayer
	explicitSoundDir string
	homeDir          func() (string, error)
}

// NewChimeService constructs a ChimeService with optional player and directory overrides.
func NewChimeService(opts ...ChimeServiceOptions) *ChimeService {
	var cfg ChimeServiceOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	player := cfg.Player
	if player == nil {
		player = &MacAfplayAdapter{}
	}
	homeFn := cfg.HomeDir
	if homeFn == nil {
		homeFn = os.UserHomeDir
	}
	return &ChimeService{
		player:           player,
		explicitSoundDir: cfg.SoundDir,
		homeDir:          homeFn,
	}
}

func (s *ChimeService) resolveSoundDir() (string, error) {
	if s.explicitSoundDir != "" {
		return s.explicitSoundDir, nil
	}
	if dir := os.Getenv("LUMA_SOUND_DIR"); dir != "" {
		return dir, nil
	}
	if dir := os.Getenv("TEMPO_SOUND_DIR"); dir != "" {
		return dir, nil
	}
	home, err := s.homeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".luma", "sounds"), nil
}

// EnsureCached synthesizes and caches the WAV file for id on disk if not already present.
func (s *ChimeService) EnsureCached(id ChimeID) (string, error) {
	if id == ChimeMute {
		return "", nil
	}
	dir, err := s.resolveSoundDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	filePath := filepath.Join(dir, id+".wav")
	if info, err := os.Stat(filePath); err == nil && info.Size() > 44 {
		return filePath, nil
	}
	wav, err := SynthesizeChimeWav(id)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filePath, wav, 0o644); err != nil {
		return "", err
	}
	return filePath, nil
}

// Play ensures the chime WAV is cached and plays it through the configured AudioPlayer.
func (s *ChimeService) Play(id ChimeID) error {
	if id == ChimeMute {
		return nil
	}
	filePath, err := s.EnsureCached(id)
	if err != nil {
		return err
	}
	if filePath == "" {
		return nil
	}
	return s.player.PlayFile(filePath)
}
