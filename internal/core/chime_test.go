package core_test

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/WheatXie/Luma/internal/core"
)

type mockAudioPlayer struct {
	played []string
	err    error
}

func (m *mockAudioPlayer) PlayFile(filePath string) error {
	m.played = append(m.played, filePath)
	return m.err
}

func TestSynthesizeChimeWavHeadersAndPresets(t *testing.T) {
	if len(core.ChimeOrder) != 5 || core.ChimeOrder[0] != core.ChimeCrystal || core.ChimeOrder[4] != core.ChimeMute {
		t.Fatalf("unexpected chime order: %v", core.ChimeOrder)
	}

	wantSamples := map[core.ChimeID]int{
		core.ChimeCrystal: 31752, // ceil(0.72 * 44100)
		core.ChimeMarimba: 34398, // ceil(0.78 * 44100)
		core.ChimeChime:   42336, // ceil(0.96 * 44100)
		core.ChimePulse:   27342, // ceil(0.62 * 44100)
	}
	for id, wantCount := range wantSamples {
		wav, err := core.SynthesizeChimeWav(id)
		if err != nil {
			t.Fatalf("SynthesizeChimeWav(%q): %v", id, err)
		}
		if len(wav) <= 44 {
			t.Fatalf("%s WAV too short: %d", id, len(wav))
		}
		if string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" || string(wav[12:16]) != "fmt " || string(wav[36:40]) != "data" {
			t.Fatalf("%s missing RIFF/WAVE/fmt/data chunks", id)
		}
		if got := binary.LittleEndian.Uint32(wav[4:8]); got != uint32(len(wav)-8) {
			t.Fatalf("%s RIFF size = %d, want %d", id, got, len(wav)-8)
		}
		if got := binary.LittleEndian.Uint32(wav[16:20]); got != 16 {
			t.Fatalf("%s fmt chunk size = %d", id, got)
		}
		if got := binary.LittleEndian.Uint16(wav[20:22]); got != 1 {
			t.Fatalf("%s PCM format = %d", id, got)
		}
		if got := binary.LittleEndian.Uint16(wav[22:24]); got != 1 {
			t.Fatalf("%s channels = %d", id, got)
		}
		if got := binary.LittleEndian.Uint32(wav[24:28]); got != 44100 {
			t.Fatalf("%s sample rate = %d", id, got)
		}
		if got := binary.LittleEndian.Uint32(wav[28:32]); got != 44100*2 {
			t.Fatalf("%s byte rate = %d", id, got)
		}
		if got := binary.LittleEndian.Uint16(wav[32:34]); got != 2 {
			t.Fatalf("%s block align = %d", id, got)
		}
		if got := binary.LittleEndian.Uint16(wav[34:36]); got != 16 {
			t.Fatalf("%s bits per sample = %d", id, got)
		}
		dataSize := int(binary.LittleEndian.Uint32(wav[40:44]))
		if dataSize != len(wav)-44 || dataSize%2 != 0 {
			t.Fatalf("%s data size = %d, total = %d", id, dataSize, len(wav))
		}
		if got := dataSize / 2; got != wantCount {
			t.Fatalf("%s sample count = %d, want %d", id, got, wantCount)
		}
		nonZero := false
		for i := 44; i+1 < len(wav); i += 2 {
			if binary.LittleEndian.Uint16(wav[i:i+2]) != 0 {
				nonZero = true
				break
			}
		}
		if !nonZero {
			t.Fatalf("%s WAV contains only silence", id)
		}
	}

	if _, err := core.SynthesizeChimeWav(core.ChimeMute); err == nil {
		t.Fatal("mute preset should not synthesize a WAV")
	}
	if _, err := core.SynthesizeChimeWav("bogus"); err == nil {
		t.Fatal("unknown preset should return an error")
	}
}

func TestChimeServiceCachesAndUsesInjectedPlayer(t *testing.T) {
	soundDir := t.TempDir()
	player := &mockAudioPlayer{}
	service := core.NewChimeService(core.ChimeServiceOptions{Player: player, SoundDir: soundDir})

	path, err := service.EnsureCached(core.ChimeCrystal)
	if err != nil {
		t.Fatalf("EnsureCached: %v", err)
	}
	if filepath.Dir(path) != soundDir || filepath.Base(path) != "crystal.wav" {
		t.Fatalf("cache path = %q", path)
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() <= 44 {
		t.Fatalf("cached WAV invalid: info=%v err=%v", info, err)
	}

	if err := service.Play(core.ChimeCrystal); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if len(player.played) != 1 || player.played[0] != path {
		t.Fatalf("player calls = %v, want [%s]", player.played, path)
	}

	if err := os.WriteFile(path, []byte("short"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := service.Play(core.ChimeCrystal); err != nil {
		t.Fatalf("Play after truncate: %v", err)
	}
	info, err = os.Stat(path)
	if err != nil || info.Size() <= 44 {
		t.Fatalf("short cache entry was not regenerated: info=%v err=%v", info, err)
	}
	if len(player.played) != 2 {
		t.Fatalf("player calls after regenerate = %d, want 2", len(player.played))
	}

	if err := service.Play(core.ChimeMute); err != nil {
		t.Fatalf("mute Play: %v", err)
	}
	if len(player.played) != 2 {
		t.Fatalf("mute triggered playback: %v", player.played)
	}
	if path, err := service.EnsureCached(core.ChimeMute); err != nil || path != "" {
		t.Fatalf("mute EnsureCached = (%q, %v), want empty", path, err)
	}
}

func TestChimeServiceEnvironmentAndHomeFallback(t *testing.T) {
	envDir := t.TempDir()
	t.Setenv("LUMA_SOUND_DIR", envDir)
	t.Setenv("TEMPO_SOUND_DIR", "")
	player := &mockAudioPlayer{}
	service := core.NewChimeService(core.ChimeServiceOptions{Player: player})
	path, err := service.EnsureCached(core.ChimePulse)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != envDir {
		t.Fatalf("env sound dir ignored: %q", path)
	}

	home := t.TempDir()
	t.Setenv("LUMA_SOUND_DIR", "")
	t.Setenv("TEMPO_SOUND_DIR", "")
	service = core.NewChimeService(core.ChimeServiceOptions{
		Player:  player,
		HomeDir: func() (string, error) { return home, nil },
	})
	path, err = service.EnsureCached(core.ChimeMarimba)
	if err != nil {
		t.Fatal(err)
	}
	wantDir := filepath.Join(home, ".luma", "sounds")
	if filepath.Dir(path) != wantDir {
		t.Fatalf("home fallback = %q, want %q", path, wantDir)
	}
}
