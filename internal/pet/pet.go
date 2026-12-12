// Compact-graceful pixel-art cat companion with 5 coats, fluid roaming, rotary gallop & bug-pounce scene.
package pet

import (
	"math"
	"math/rand/v2"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
)

// SpriteSurfaceLike is a lightweight structural contract matching *art.HybridSurface.
type SpriteSurfaceLike interface {
	PlotSpritePixelAlpha(sx, sy float64, rgb art.RGB, alpha float64)
	AddSpriteGlow(cx, cy, rx, ry float64, rgb art.RGB, intensity float64)
}

// PetUpdateOptions provides per-frame timer and terminal state to PixelPet.Update.
type PetUpdateOptions struct {
	IsRunning     bool
	IsPaused      bool
	IdleSeconds   float64
	JustCompleted bool
	JustStarted   bool
	Cols          int
}

// PetParticleKind identifies the kind of ambient or celebratory pet particle.
type PetParticleKind = string

const (
	PetParticleWisp  PetParticleKind = "wisp"
	PetParticlePetal PetParticleKind = "petal"
	PetParticleZzz   PetParticleKind = "zzz"
	PetParticleHeart PetParticleKind = "heart"
)

// PetParticleView is a read-only snapshot of an active pet particle.
type PetParticleView struct {
	Kind  PetParticleKind
	SX    float64
	SY    float64
	Age   float64
	TTL   float64
	Phase float64
	Large bool
}

// PetBugView is a read-only snapshot of the active glowing bug target.
type PetBugView struct {
	Active    bool
	X         float64
	YOffset   float64
	WingPhase float64
	Escaping  bool
}

// PetRenderState captures the pet state consumed by KittyPetRenderer.
type PetRenderState struct {
	Coat          core.CatCoat
	Action        core.CatAction
	ActionElapsed float64
	X             float64
	Facing        int // 1 or -1
	Time          float64
	IsBlinking    bool
	Particles     []PetParticleView
	Bug           *PetBugView
}

type coatPalette struct {
	outline         art.RGB
	hasOutlinePulse bool
	outlinePulse    art.RGB
	fur             art.RGB
	furShadow       art.RGB
	highlight       art.RGB
	patchA          art.RGB
	patchB          art.RGB
	stripe          art.RGB
	eye             art.RGB
	closedEye       art.RGB
	nose            art.RGB
	shadow          art.RGB
	bodyAlpha       float64
}

var coatPalettes = map[core.CatCoat]coatPalette{
	"calico": {
		outline:   art.HexToRGB("#141522"),
		fur:       art.HexToRGB("#f6f7ff"),
		furShadow: art.HexToRGB("#c4cce6"),
		highlight: art.HexToRGB("#ffffff"),
		patchA:    art.HexToRGB("#ff9a52"),
		patchB:    art.HexToRGB("#5d657d"),
		stripe:    art.HexToRGB("#e4782e"),
		eye:       art.HexToRGB("#1e2030"),
		closedEye: art.HexToRGB("#5d657d"),
		nose:      art.HexToRGB("#ff7fa8"),
		shadow:    art.HexToRGB("#141522"),
		bodyAlpha: 1,
	},
	"void": {
		outline:   art.HexToRGB("#0c0d16"),
		fur:       art.HexToRGB("#282c42"),
		furShadow: art.HexToRGB("#171926"),
		highlight: art.HexToRGB("#3d425e"),
		patchA:    art.HexToRGB("#2e3248"),
		patchB:    art.HexToRGB("#1c1f2e"),
		stripe:    art.HexToRGB("#2e3248"),
		eye:       art.HexToRGB("#62f5a8"),
		closedEye: art.HexToRGB("#3f8c6c"),
		nose:      art.HexToRGB("#735a78"),
		shadow:    art.HexToRGB("#0c0d16"),
		bodyAlpha: 1,
	},
	"ginger": {
		outline:   art.HexToRGB("#21141c"),
		fur:       art.HexToRGB("#ffa956"),
		furShadow: art.HexToRGB("#d9772c"),
		highlight: art.HexToRGB("#fff3df"),
		patchA:    art.HexToRGB("#eb8438"),
		patchB:    art.HexToRGB("#d66b2c"),
		stripe:    art.HexToRGB("#cf5e24"),
		eye:       art.HexToRGB("#1e1a26"),
		closedEye: art.HexToRGB("#6e3a20"),
		nose:      art.HexToRGB("#ff7f96"),
		shadow:    art.HexToRGB("#141522"),
		bodyAlpha: 1,
	},
	"ghost": {
		outline:         art.HexToRGB("#3df7c8"),
		hasOutlinePulse: true,
		outlinePulse:    art.HexToRGB("#96ffea"),
		fur:             art.HexToRGB("#133642"),
		furShadow:       art.HexToRGB("#0a1e26"),
		highlight:       art.HexToRGB("#1e4e5e"),
		patchA:          art.HexToRGB("#184250"),
		patchB:          art.HexToRGB("#0e2630"),
		stripe:          art.HexToRGB("#1e4e5e"),
		eye:             art.HexToRGB("#e4fff8"),
		closedEye:       art.HexToRGB("#52d8ba"),
		nose:            art.HexToRGB("#6ef7d8"),
		shadow:          art.HexToRGB("#1a524d"),
		bodyAlpha:       0.88,
	},
	"sakura": {
		outline:   art.HexToRGB("#5c2848"),
		fur:       art.HexToRGB("#fff0f6"),
		furShadow: art.HexToRGB("#e8b8d0"),
		highlight: art.HexToRGB("#ffffff"),
		patchA:    art.HexToRGB("#ff92c2"),
		patchB:    art.HexToRGB("#ffb8d8"),
		stripe:    art.HexToRGB("#ff86ba"),
		eye:       art.HexToRGB("#451833"),
		closedEye: art.HexToRGB("#9e4d78"),
		nose:      art.HexToRGB("#ff6fa3"),
		shadow:    art.HexToRGB("#4c243d"),
		bodyAlpha: 1,
	},
}

// Cozy 14x9 short-legged half-block fallback sprites facing RIGHT (mirrored when facing LEFT).
// Compact Last-Tick proportions with short solid legs, shaded far legs (`S`), strictly 1x2 vertical eyes (`I`).
// Every row has exact length 14, every frame has exact height 9.
type spriteFrame [9]string

const (
	petSpriteW = 14
	petSpriteH = 9
)

var (
	frameSitIdle = spriteFrame{
		".......O...O..",
		"......OPOOOQO.",
		"......OFFIFIO.",
		"......OFFIFIO.",
		"..O..OOFFHNHO.",
		".OQ.OFFPPFHHO.",
		"..OOOFFPFFHHO.",
		"...OFFFFOSOHO.",
		"...sOOOOOOOOs.",
	}

	frameSitBlink = spriteFrame{
		".......O...O..",
		"......OPOOOQO.",
		"......OFFFFFO.",
		"......OFFEFEO.",
		"..O..OOFFHNHO.",
		".OQ.OFFPPFHHO.",
		"..OOOFFPFFHHO.",
		"...OFFFFOSOHO.",
		"...sOOOOOOOOs.",
	}

	frameSitTailSwish = spriteFrame{
		".......O...O..",
		"......OPOOOQO.",
		"......OFFIFIO.",
		"...O..OFFIFIO.",
		"..OQ.OOFFHNHO.",
		"...OOFFPPFHHO.",
		"...OOFFPFFHHO.",
		"...OFFFFOSOHO.",
		"...sOOOOOOOOs.",
	}

	// True diagonal 4-beat dainty walk (S = far legs, F/H = near legs, ZERO 顺拐!)
	frameWalk0 = spriteFrame{
		"..............",
		".......O...O..",
		"..O...OPOOOQO.",
		".OQ...OFFIFIO.",
		"..OOOOOFFIFIO.",
		"...OFFPPFHNHO.",
		"...OFFSSSSFFO.",
		"...OHOOSOOHOO.",
		"...sOO.OOs....",
	}

	frameWalk1 = spriteFrame{
		"..............",
		".......O...O..",
		"...O..OPOOOQO.",
		"..OQ..OFFIFIO.",
		"...OOOOFFIFIO.",
		"...OFFPPFHNHO.",
		"...OFFSSSSFFO.",
		"...OHOOSO.OHO.",
		"...sOOOOO.OOs.",
	}

	frameWalk2 = spriteFrame{
		"..............",
		".......O...O..",
		"...O..OPOOOQO.",
		"..OQ..OFFIFIO.",
		"...OOOOFFIFIO.",
		"...OFFPPFHNHO.",
		"...OSSFFSFSSO.",
		"...OSOOHOOSOO.",
		"...sOO.OOs....",
	}

	frameWalk3 = spriteFrame{
		"..............",
		".......O...O..",
		"..O...OPOOOQO.",
		".OQ...OFFIFIO.",
		"..OOOOOFFIFIO.",
		"...OFFPPFHNHO.",
		"...OSSFFSFSSO.",
		"...OSOOHO.OSO.",
		"...sOOOOO.OOs.",
	}

	// Wide-open athletic gallop (full 14px airborne stretch -> tucked mid-air -> hind push-off)
	frameRun0 = spriteFrame{
		"..............",
		"..............",
		"........O...O.",
		"OO.....OPOOOQO",
		"QFFOOOOOFFIFIO",
		".OOOFFPPFFIFIO",
		"..OFFSSSSFHNHO",
		".OHFOO...OOFHO",
		".OOO.......OOO",
	}

	frameRun1 = spriteFrame{
		"..............",
		".......O...O..",
		"......OPOOOQO.",
		"..OO.OOFFIFIO.",
		".OQQOFFPFIFIO.",
		"..OOOFFPFFNHO.",
		"....OFFSSSFFO.",
		".....OHO.OHO..",
		".....OOO.OOO..",
	}

	frameRun2 = spriteFrame{
		"..............",
		"........O...O.",
		".......OPOOOQO",
		"OO..OOOOFFIFIO",
		"QFOOFFPPFFIFIO",
		".OOOFFPFFSHNHO",
		"...OFFSSSSFFHO",
		"..OHO.OSO..OOO",
		"..OOO.OOO.....",
	}

	frameGroom0 = spriteFrame{
		"......O...O...",
		".....OPOOOQO..",
		".....OFFFFFO..",
		".....OFFEFEO..",
		".O..OOFFHNHO..",
		"OQ.OFFPPFHHHO.",
		".OOOFFPFFHFFO.",
		"..OFFFFOSOOO..",
		"..sOOOOOOOs...",
	}

	frameGroom1 = spriteFrame{
		"......O...O...",
		".....OPOOOQO..",
		".....OFFFFFO..",
		".....OFFEFEOO.",
		".O..OOFFHNHOHO",
		"OQ.OFFPPFHHFFO",
		".OOOFFPFFHHO..",
		"..OFFFFOSO....",
		"..sOOOOOOOs...",
	}

	frameStretch = spriteFrame{
		"..O...........",
		".OQ...........",
		"..OO..........",
		"..OFFO..O...O.",
		"...OFFOOPOOOQO",
		"...OFFFFOFEFEO",
		"...OFOOSOFHNHO",
		"...OHOOSOFFHHO",
		"...sOOOO.OOOOO",
	}

	frameYawn = spriteFrame{
		".......O...O..",
		"......OPOOOQO.",
		"......OFFFFFO.",
		"......OFFEFEO.",
		"..O..OOFFHNHO.",
		".OQ.OFFPPFHHO.",
		"..OOOFFPFFHHO.",
		"...OFFFFOSOHO.",
		"...sOOOOOOOOs.",
	}

	frameSleepA = spriteFrame{
		"..............",
		"..............",
		"..............",
		".......O...O..",
		"...OOOOOPOOOQO",
		"..OFFPPFOFEFEO",
		"..OQFFFFOFHNHO",
		"..OOFFQQSSHHHO",
		"...sOOOOOOOOOs",
	}

	frameSleepB = spriteFrame{
		"..............",
		"..............",
		"....OOO.......",
		"...OFFPOPOOQO.",
		"..OFFPPFOFEFEO",
		"..OFFFFFOFHNHO",
		"..OQFFFFOFHHHO",
		"..OOFFQQSSHHHO",
		"...sOOOOOOOOOs",
	}

	frameHappyHop = spriteFrame{
		".......O...O..",
		"..O...OPOOOQO.",
		".OQ...OFFIFIO.",
		"..OOOOOFFIFIO.",
		"...OFFPPFHNHO.",
		"...OFFSSSSFFO.",
		"...OHOOSO.OHO.",
		"...OOOOOO.OOO.",
		"..............",
	}

	frameCrouch0 = spriteFrame{
		"..............",
		"..............",
		".......O...O..",
		"......OPOOOQO.",
		"...OOOOFFIFIO.",
		".OOFFPPFFIFIO.",
		"OQOFFPPFFHNHO.",
		"..OOHOOSOOHOO.",
		"..sOOOOOOOOOs.",
	}

	frameCrouch1 = spriteFrame{
		"..............",
		"..O...........",
		".OQ....O...O..",
		"..OOOOOPOOOQO.",
		"...OFFPFFIFIO.",
		"...OFFPFFIFIO.",
		"...OFFFFFHNHO.",
		"...OHOOSOOHOO.",
		"...sOOOOOOOOs.",
	}

	framePounce0 = spriteFrame{
		".......O...O..",
		"......OPOOOQO.",
		"......OFFIFIO.",
		"..OOOOOFFIFIO.",
		"OQOFFPPFFHNHOO",
		".OOOFFPFFHHFHO",
		"...OFFSSSSOOO.",
		"...OHOOSO.....",
		"...sOOOOO.....",
	}

	framePounce1 = spriteFrame{
		".......O...O..",
		"......OPOOOQO.",
		"..OOOOOFFIFIO.",
		"OQOFFPPFFIFIOO",
		".OOOFFPFFHNFHO",
		"...OFFSSSSOOO.",
		"..OHFO.OSO....",
		"..OOO..OOO....",
		"..............",
	}

	frameLookUp = spriteFrame{
		".......O...O..",
		"......OPOOOQO.",
		"......OFFIFIO.",
		"..O...OFFIFIO.",
		".OQ..OOFFHNHO.",
		"..OOOFFPPFHHO.",
		"...OOFFPFFHHO.",
		"...OFFFFOSOHO.",
		"...sOOOOOOOOs.",
	}
)

type petParticle struct {
	kind  PetParticleKind
	sx    float64
	sy    float64
	vx    float64
	vy    float64
	age   float64
	ttl   float64
	phase float64
	large bool
}

type internalBug struct {
	active      bool
	x           float64
	yOffset     float64
	baseYOffset float64
	vx          float64
	vyOffset    float64
	wingPhase   float64
	escaping    bool
	hoverDir    int // 1 or -1
	age         float64
}

var (
	glyphZSmall = []string{"111", "010", "111"}
	glyphZLarge = []string{"1111", "0010", "0100", "1111"}
	glyphHeart  = []string{"01010", "11111", "01110", "00100"}

	petWispTip  = art.HexToRGB("#1ccfa8")
	petWispBody = art.HexToRGB("#4affd2")
	petWispCore = art.HexToRGB("#e8fffb")
	petPetalA   = art.HexToRGB("#ff9ec8")
	petPetalB   = art.HexToRGB("#fff2f8")
	petHeartRGB = art.HexToRGB("#ff7da8")
	petZzzRGB   = art.HexToRGB("#c2cce8")
	petBugBody  = art.HexToRGB("#ffd45a")
	petBugCore  = art.HexToRGB("#fff7c2")
	petBugWing  = art.HexToRGB("#c8ffdf")
)

func jsRound(v float64) int {
	return int(math.Floor(v + 0.5))
}

// PixelPet drives the cat companion state machine, roaming, bug-pounce scene, particles, and half-block fallback rendering.
type PixelPet struct {
	coat          core.CatCoat
	action        core.CatAction
	actionTimer   float64
	actionElapsed float64
	time          float64
	x             float64
	minX          float64
	maxX          float64
	facing        int
	walkSpeed     float64
	runSpeed      float64

	blinkTimer   float64
	isBlinking   bool
	zzzTimer     float64
	ambientTimer float64
	particles    []petParticle

	bug               *internalBug
	bugCooldown       float64
	pounceStartledBug bool

	// Reusable view buffers to avoid per-frame allocations in GetRenderState.
	particleViews []PetParticleView
	bugView       PetBugView
}

// NewPixelPet creates a PixelPet with the given coat (defaults to "calico").
func NewPixelPet(coat ...core.CatCoat) *PixelPet {
	c := core.CatCoat("calico")
	if len(coat) > 0 && coat[0] != "" {
		c = coat[0]
	}
	return &PixelPet{
		coat:          c,
		action:        "sit_idle",
		actionTimer:   3.2,
		actionElapsed: 0,
		time:          0,
		x:             10,
		minX:          4,
		maxX:          60,
		facing:        1,
		walkSpeed:     3.2,
		runSpeed:      10.6,
		blinkTimer:    3.4,
		isBlinking:    false,
		zzzTimer:      1.0,
		ambientTimer:  0.9,
		particles:     make([]petParticle, 0, 8),
		bugCooldown:   7.8,
		particleViews: make([]PetParticleView, 0, 8),
	}
}

// SetCoat switches the cat coat and clears coat-specific ambient particles.
func (p *PixelPet) SetCoat(coat core.CatCoat) {
	p.coat = coat
	dst := p.particles[:0]
	for _, pt := range p.particles {
		if pt.kind != PetParticleWisp && pt.kind != PetParticlePetal {
			dst = append(dst, pt)
		}
	}
	p.particles = dst
	p.ambientTimer = 0.25
}

// GetAction returns the current CatAction.
func (p *PixelPet) GetAction() core.CatAction {
	return p.action
}

// GetRenderState returns the current render state snapshot, reusing internal view slices.
func (p *PixelPet) GetRenderState() PetRenderState {
	views := p.particleViews[:0]
	for i := range p.particles {
		pt := &p.particles[i]
		views = append(views, PetParticleView{
			Kind:  pt.kind,
			SX:    pt.sx,
			SY:    pt.sy,
			Age:   pt.age,
			TTL:   pt.ttl,
			Phase: pt.phase,
			Large: pt.large,
		})
	}
	p.particleViews = views

	var bugPtr *PetBugView
	if p.bug != nil && p.bug.active {
		p.bugView = PetBugView{
			Active:    true,
			X:         p.bug.x,
			YOffset:   p.bug.yOffset,
			WingPhase: p.bug.wingPhase,
			Escaping:  p.bug.escaping,
		}
		bugPtr = &p.bugView
	}

	return PetRenderState{
		Coat:          p.coat,
		Action:        p.action,
		ActionElapsed: p.actionElapsed,
		X:             p.x,
		Facing:        p.facing,
		Time:          p.time,
		IsBlinking:    p.isBlinking,
		Particles:     p.particleViews,
		Bug:           bugPtr,
	}
}

func (p *PixelPet) setAction(next core.CatAction, duration float64) {
	p.action = next
	p.actionTimer = duration
	p.actionElapsed = 0
	if next == "walk_left" || next == "run_left" {
		p.facing = -1
	}
	if next == "walk_right" || next == "run_right" {
		p.facing = 1
	}
	if next == "pounce_bug" {
		p.pounceStartledBug = false
	}
}

func (p *PixelPet) isSleeping() bool {
	return p.action == "sleep_curl" || p.action == "sleep_loaf"
}

func (p *PixelPet) isBugHuntingAction() bool {
	return p.action == "crouch_stalk" || p.action == "pounce_bug" || p.action == "look_up"
}

func (p *PixelPet) spawnHeartBurst() {
	x1 := p.x + 2.0
	x2 := p.x + 6.5
	if p.facing == 1 {
		x1 = p.x + 6.5
		x2 = p.x + 2.5
	}
	p.particles = append(p.particles,
		petParticle{
			kind:  PetParticleHeart,
			sx:    x1,
			sy:    -10,
			vx:    0.35,
			vy:    -2.0,
			age:   0,
			ttl:   1.5,
			phase: 0,
		},
		petParticle{
			kind:  PetParticleHeart,
			sx:    x2,
			sy:    -8,
			vx:    -0.35,
			vy:    -1.7,
			age:   0.15,
			ttl:   1.35,
			phase: 1.4,
		},
	)
}

func (p *PixelPet) chooseRoamDirection() int {
	span := math.Max(1, p.maxX-p.minX)
	ratio := (p.x - p.minX) / span
	if ratio < 0.22 {
		return 1
	}
	if ratio > 0.78 {
		return -1
	}
	if rand.Float64() > 0.5 {
		return 1
	}
	return -1
}

func (p *PixelPet) pickNextAction(opts PetUpdateOptions) {
	r := rand.Float64()
	if opts.IsPaused || opts.IdleSeconds >= 12 {
		if r < 0.72 {
			p.setAction("sleep_loaf", 5.8+rand.Float64()*4.8)
		} else if r < 0.88 {
			p.setAction("yawn", 1.9)
		} else {
			p.setAction("sit_idle", 3.2+rand.Float64()*2.2)
		}
		return
	}

	roamSpan := p.maxX - p.minX
	dir := p.chooseRoamDirection()

	if opts.IsRunning {
		if r < 0.24 {
			p.setAction("sit_idle", 2.8+rand.Float64()*2.2)
		} else if r < 0.38 {
			p.setAction("groom_paw", 2.6+rand.Float64()*1.4)
		} else if r < 0.68 {
			dur := math.Min(4.8, 2.2+rand.Float64()*2.4)
			if dir == 1 {
				p.setAction("walk_right", dur)
			} else {
				p.setAction("walk_left", dur)
			}
		} else if r < 0.90 && roamSpan >= 12 {
			dur := math.Min(2.6, 1.3+rand.Float64()*1.2)
			if dir == 1 {
				p.setAction("run_right", dur)
			} else {
				p.setAction("run_left", dur)
			}
		} else {
			p.setAction("stretch", 2.3)
		}
		return
	}

	if r < 0.24 {
		p.setAction("sit_idle", 2.6+rand.Float64()*2.0)
	} else if r < 0.38 {
		p.setAction("groom_paw", 2.5+rand.Float64()*1.3)
	} else if r < 0.65 {
		dur := math.Min(4.6, 2.0+rand.Float64()*2.2)
		if dir == 1 {
			p.setAction("walk_right", dur)
		} else {
			p.setAction("walk_left", dur)
		}
	} else if r < 0.87 && roamSpan >= 12 {
		dur := math.Min(2.5, 1.2+rand.Float64()*1.2)
		if dir == 1 {
			p.setAction("run_right", dur)
		} else {
			p.setAction("run_left", dur)
		}
	} else if r < 0.94 {
		p.setAction("stretch", 2.2)
	} else {
		p.setAction("yawn", 1.9)
	}
}

func (p *PixelPet) spawnBug(cols int) {
	colsF := float64(cols)
	catCenter := p.x + 5.0
	spaceRight := colsF - 6 - catCenter
	spaceLeft := catCenter - 6
	dir := -1
	if spaceRight >= spaceLeft {
		dir = 1
	}
	spawnDist := 12 + rand.Float64()*6
	startX := math.Max(4, math.Min(colsF-5, catCenter+float64(dir)*spawnDist))
	baseY := 5.0 + rand.Float64()*3.0

	p.bug = &internalBug{
		active:      true,
		x:           startX,
		yOffset:     baseY + 4.5,
		baseYOffset: baseY,
		vx:          float64(-dir) * (4.6 + rand.Float64()*1.4),
		vyOffset:    -2.4,
		wingPhase:   rand.Float64() * math.Pi * 2,
		escaping:    false,
		hoverDir:    dir,
		age:         0,
	}
}

func (p *PixelPet) updateBug(safeDt float64, opts PetUpdateOptions) {
	awake := !p.isSleeping() && !opts.IsPaused && p.action != "happy_hop"

	if p.bug == nil || !p.bug.active {
		if awake && !p.isBugHuntingAction() {
			p.bugCooldown -= safeDt
			if p.bugCooldown <= 0 {
				p.spawnBug(opts.Cols)
				p.bugCooldown = 12 + rand.Float64()*6
			}
		}
		return
	}

	b := p.bug
	b.age += safeDt
	if b.escaping {
		b.wingPhase += safeDt * 26
	} else {
		b.wingPhase += safeDt * 15
	}

	if b.escaping {
		b.vx += float64(b.hoverDir) * 4.5 * safeDt
		b.vyOffset += 14 * safeDt
		b.x += b.vx * safeDt
		b.yOffset += b.vyOffset * safeDt
		if b.yOffset > 46 || b.x < -4 || b.x > float64(opts.Cols)+4 || b.age > 10 {
			b.active = false
			p.bug = nil
		}
		return
	}

	catCenter := p.x + 5.0
	relX := b.x - catCenter
	absDist := math.Abs(relX)
	const targetHoverDist = 4.0 // Hovers right ahead of cat's nose inside Kitty 10-col canvas

	if p.action == "crouch_stalk" {
		desiredX := catCenter + float64(p.facing)*targetHoverDist
		dx := desiredX - b.x
		b.x += math.Max(-3.6, math.Min(3.6, dx*1.9)) * safeDt
		b.yOffset = b.baseYOffset + math.Sin(p.time*4.2+b.age)*1.3
	} else if p.action == "pounce_bug" {
		b.yOffset = b.baseYOffset + math.Sin(p.time*6.0)*1.1
		if !p.pounceStartledBug && (p.actionElapsed >= 0.25 || absDist < 3.6) {
			p.pounceStartledBug = true
			b.escaping = true
			b.hoverDir = p.facing
			b.vx = float64(p.facing) * 9.5
			b.vyOffset = 19.0
		}
	} else {
		desiredX := catCenter + float64(b.hoverDir)*(targetHoverDist+1.4)
		dx := desiredX - b.x
		b.x += math.Max(-5.6, math.Min(5.6, dx*1.3)) * safeDt
		targetY := b.baseYOffset + math.Sin(p.time*3.6)*1.4
		b.yOffset += (targetY - b.yOffset) * math.Min(1, safeDt*3.0)

		if awake && absDist >= 3.2 && absDist <= 13 && b.yOffset >= 2.5 && b.yOffset <= 10.5 {
			if relX >= 0 {
				p.facing = 1
			} else {
				p.facing = -1
			}
			p.setAction("crouch_stalk", 1.35)
		} else if b.age > 8.5 {
			b.escaping = true
			b.vx = float64(b.hoverDir) * 8.0
			b.vyOffset = 16.0
		}
	}
}

// Update advances the pet animation, locomotion, bug-pounce scene, blinking, and particles by dt seconds.
func (p *PixelPet) Update(dt float64, opts PetUpdateOptions) {
	safeDt := math.Min(0.1, math.Max(0.001, dt))
	p.time += safeDt
	p.actionElapsed += safeDt

	p.minX = 4
	colsF := float64(opts.Cols)
	rawMaxX := math.Max(18, math.Floor(colsF-13))
	if opts.Cols < 24 {
		p.maxX = math.Max(p.minX+4, colsF-11)
	} else {
		p.maxX = rawMaxX
	}
	if p.x < p.minX {
		p.x = p.minX
	}
	if p.x > p.maxX {
		p.x = p.maxX
	}

	if opts.JustCompleted {
		if p.action != "happy_hop" {
			p.setAction("happy_hop", 2.6)
			p.spawnHeartBurst()
			if p.bug != nil && p.bug.active {
				p.bug.escaping = true
				p.bug.vx = float64(p.facing) * 9.0
				p.bug.vyOffset = 18.0
			}
		}
	} else if opts.JustStarted && p.isSleeping() {
		p.setAction("stretch", 2.0)
	}

	p.actionTimer -= safeDt
	if p.actionTimer <= 0 {
		switch p.action {
		case "crouch_stalk":
			p.setAction("pounce_bug", 0.78)
		case "pounce_bug":
			if p.bug != nil && p.bug.active && !p.bug.escaping {
				p.bug.escaping = true
				p.bug.hoverDir = p.facing
				p.bug.vx = float64(p.facing) * 9.5
				p.bug.vyOffset = 19.0
			}
			p.setAction("look_up", 1.5)
		case "look_up":
			if rand.Float64() < 0.55 {
				p.setAction("sit_idle", 2.6+rand.Float64()*1.8)
			} else {
				dir := p.chooseRoamDirection()
				dur := 2.2 + rand.Float64()*1.8
				if dir == 1 {
					p.setAction("walk_right", dur)
				} else {
					p.setAction("walk_left", dur)
				}
			}
		default:
			p.pickNextAction(opts)
		}
	}

	// Smooth continuous horizontal locomotion
	switch p.action {
	case "walk_left":
		p.facing = -1
		p.x -= p.walkSpeed * safeDt
		if p.x <= p.minX {
			p.x = p.minX
			p.facing = 1
			p.setAction("sit_idle", 2.6+rand.Float64()*1.8)
		}
	case "walk_right":
		p.facing = 1
		p.x += p.walkSpeed * safeDt
		if p.x >= p.maxX {
			p.x = p.maxX
			p.facing = -1
			p.setAction("sit_idle", 2.6+rand.Float64()*1.8)
		}
	case "run_left":
		p.facing = -1
		p.x -= p.runSpeed * safeDt
		if p.x <= p.minX {
			p.x = p.minX
			p.facing = 1
			p.setAction("sit_idle", 2.4+rand.Float64()*1.6)
		}
	case "run_right":
		p.facing = 1
		p.x += p.runSpeed * safeDt
		if p.x >= p.maxX {
			p.x = p.maxX
			p.facing = -1
			p.setAction("sit_idle", 2.4+rand.Float64()*1.6)
		}
	case "pounce_bug":
		// Parabolic forward lunge synchronized with vertical leap arc (t in 0.06..0.56s)
		if p.actionElapsed >= 0.06 && p.actionElapsed <= 0.56 {
			lungeProgress := (p.actionElapsed - 0.06) / 0.5
			speed := 8.8 * math.Sin(lungeProgress*math.Pi)
			p.x += float64(p.facing) * speed * safeDt
			if p.x < p.minX {
				p.x = p.minX
			}
			if p.x > p.maxX {
				p.x = p.maxX
			}
		}
	}

	p.updateBug(safeDt, opts)

	// Calm natural eye blinking (~3.5s interval)
	p.blinkTimer -= safeDt
	if p.isBlinking {
		if p.blinkTimer <= 0 {
			p.isBlinking = false
			p.blinkTimer = 3.1 + rand.Float64()*1.4
		}
	} else if p.blinkTimer <= 0 {
		p.isBlinking = true
		p.blinkTimer = 0.15
	}

	// Special coats: floating pixel teardrop wisps (ghost) & sakura petals (sakura)
	if p.coat == "ghost" || p.coat == "sakura" {
		p.ambientTimer -= safeDt
		if p.ambientTimer <= 0 {
			targetKind := PetParticlePetal
			if p.coat == "ghost" {
				targetKind = PetParticleWisp
			}
			activeCount := 0
			for i := range p.particles {
				if p.particles[i].kind == targetKind {
					activeCount++
				}
			}
			if p.coat == "ghost" && activeCount < 2 {
				onRight := true
				if activeCount == 0 {
					onRight = rand.Float64() > 0.35
				}
				offsetX := 1.6
				vx := -0.32
				if onRight {
					offsetX = 8.2
					vx = 0.32
				}
				p.particles = append(p.particles, petParticle{
					kind:  PetParticleWisp,
					sx:    p.x + offsetX + (rand.Float64()-0.5)*1.2,
					sy:    -3.5 - rand.Float64()*3.2,
					vx:    vx,
					vy:    -1.35 - rand.Float64()*0.65,
					age:   0,
					ttl:   2.4 + rand.Float64()*1.0,
					phase: rand.Float64() * math.Pi * 2,
				})
				p.ambientTimer = 1.15 + rand.Float64()*0.85
			} else if p.coat == "sakura" && activeCount < 3 {
				p.particles = append(p.particles, petParticle{
					kind:  PetParticlePetal,
					sx:    p.x + 1.0 + rand.Float64()*8.5,
					sy:    -9.5 - rand.Float64()*3.0,
					vx:    -1.1 - rand.Float64()*0.8,
					vy:    1.35 + rand.Float64()*0.75,
					age:   0,
					ttl:   2.5 + rand.Float64()*1.0,
					phase: rand.Float64() * math.Pi * 2,
				})
				p.ambientTimer = 0.95 + rand.Float64()*0.8
			} else {
				p.ambientTimer = 0.5
			}
		}
	}

	// Slow calm rising Sleep Zzz
	if p.isSleeping() {
		p.zzzTimer -= safeDt
		if p.zzzTimer <= 0 {
			zzzCount := 0
			for i := range p.particles {
				if p.particles[i].kind == PetParticleZzz {
					zzzCount++
				}
			}
			if zzzCount < 2 {
				headX := p.x + 2.2
				if p.facing == 1 {
					headX = p.x + 7.2
				}
				p.particles = append(p.particles, petParticle{
					kind:  PetParticleZzz,
					sx:    headX,
					sy:    -7.0,
					vx:    float64(p.facing) * 0.4,
					vy:    -1.35,
					age:   0,
					ttl:   2.4,
					phase: rand.Float64() * math.Pi * 2,
					large: rand.Float64() > 0.45,
				})
			}
			p.zzzTimer = 1.35
		}
	}

	// Step active particles and compact expired ones in-place (preserving order, zero alloc).
	writeIdx := 0
	for i := range p.particles {
		pt := p.particles[i]
		pt.age += safeDt
		if pt.age >= pt.ttl {
			continue
		}
		switch pt.kind {
		case PetParticleWisp:
			pt.sx += (pt.vx + math.Sin(p.time*2.2+pt.phase)*0.65) * safeDt
			pt.sy += pt.vy * safeDt
		case PetParticlePetal:
			pt.sx += (pt.vx + math.Sin(p.time*2.8+pt.phase)*0.95) * safeDt
			pt.sy += pt.vy * safeDt
		default:
			pt.sx += (pt.vx + math.Sin(p.time*1.8+pt.phase)*0.35) * safeDt
			pt.sy += pt.vy * safeDt
		}
		p.particles[writeIdx] = pt
		writeIdx++
	}
	p.particles = p.particles[:writeIdx]
}

func (p *PixelPet) getCurrentFrame() *spriteFrame {
	switch p.action {
	case "walk_left", "walk_right":
		phase := int(math.Floor(p.time*8.0)) % 4
		switch phase {
		case 0:
			return &frameWalk0
		case 1:
			return &frameWalk1
		case 2:
			return &frameWalk2
		default:
			return &frameWalk3
		}
	case "run_left", "run_right":
		phase := int(math.Floor(p.time*10.5)) % 3
		switch phase {
		case 0:
			return &frameRun0
		case 1:
			return &frameRun1
		default:
			return &frameRun2
		}
	case "groom_paw":
		if int(math.Floor(p.time*3.2))%2 == 0 {
			return &frameGroom0
		}
		return &frameGroom1
	case "stretch":
		return &frameStretch
	case "yawn":
		return &frameYawn
	case "sleep_curl", "sleep_loaf":
		if math.Sin(p.time*0.6*math.Pi*2) > 0 {
			return &frameSleepA
		}
		return &frameSleepB
	case "happy_hop":
		if int(math.Floor(p.time*4.5))%2 == 0 {
			return &frameHappyHop
		}
		return &frameSitIdle
	case "crouch_stalk":
		if int(math.Floor(p.time*2.6))%2 == 0 {
			return &frameCrouch0
		}
		return &frameCrouch1
	case "pounce_bug":
		if p.actionElapsed >= 0.14 && p.actionElapsed <= 0.52 {
			return &framePounce1
		}
		return &framePounce0
	case "look_up":
		return &frameLookUp
	default: // "sit_idle"
		if p.isBlinking {
			return &frameSitBlink
		}
		if math.Sin(p.time*1.1*math.Pi*2) > 0.52 {
			return &frameSitTailSwish
		}
		return &frameSitIdle
	}
}

func (p *PixelPet) getJumpOffsetSy() int {
	if p.action == "pounce_bug" {
		if p.actionElapsed >= 0.06 && p.actionElapsed <= 0.56 {
			u := (p.actionElapsed - 0.06) / 0.5
			return jsRound(math.Sin(u*math.Pi) * 3)
		}
	} else if p.action == "happy_hop" {
		return jsRound(math.Abs(math.Sin(p.time*4.5)) * 2)
	}
	return 0
}

// Render draws the 14x9 half-block fallback cat sprite, particles, and bug onto surface.
func (p *PixelPet) Render(surface SpriteSurfaceLike, bottomRow int) {
	pal, ok := coatPalettes[p.coat]
	if !ok {
		pal = coatPalettes["calico"]
	}
	frame := p.getCurrentFrame()

	floorSy := bottomRow*2 - 1
	startX := jsRound(p.x)
	startSy := floorSy - (petSpriteH - 1) - p.getJumpOffsetSy()

	ghostPulse := 0.5 + 0.5*math.Sin(p.time*2.4)
	activeOutline := pal.outline
	if pal.hasOutlinePulse {
		activeOutline = art.LerpRGB(pal.outline, pal.outlinePulse, ghostPulse*0.6)
	}

	if p.coat == "ghost" {
		surface.AddSpriteGlow(
			float64(startX)+float64(petSpriteW)*0.5,
			float64(startSy)+float64(petSpriteH)*0.5,
			5.0,
			3.4,
			activeOutline,
			0.08+ghostPulse*0.04,
		)
	}

	for r := 0; r < petSpriteH; r++ {
		sy := startSy + r
		rowStr := frame[r]
		for c := 0; c < petSpriteW; c++ {
			srcCol := c
			if p.facing != 1 {
				srcCol = petSpriteW - 1 - c
			}
			if srcCol >= len(rowStr) {
				continue
			}
			ch := rowStr[srcCol]
			if ch == '.' {
				continue
			}

			rgb := pal.fur
			alpha := pal.bodyAlpha

			switch ch {
			case 'O':
				rgb = activeOutline
				alpha = 1
			case 'S':
				rgb = pal.furShadow
			case 'H':
				rgb = pal.highlight
			case 'P':
				rgb = pal.patchA
			case 'Q':
				rgb = pal.patchB
			case 'T':
				rgb = pal.stripe
			case 'N':
				rgb = pal.nose
				alpha = 1
			case 'I':
				rgb = pal.eye
				alpha = 1
			case 'E':
				rgb = pal.closedEye
				alpha = 1
			case 's':
				rgb = pal.shadow
				alpha = 0.42
			}

			surface.PlotSpritePixelAlpha(float64(startX+c), float64(sy), rgb, alpha)
		}
	}

	p.renderParticles(surface, floorSy)
	p.renderBug(surface, floorSy)
}

func (p *PixelPet) renderBug(surface SpriteSurfaceLike, floorSy int) {
	if p.bug == nil || !p.bug.active {
		return
	}
	bx := jsRound(p.bug.x)
	by := jsRound(float64(floorSy) - p.bug.yOffset*0.6)
	wingUp := math.Sin(p.bug.wingPhase) >= 0

	surface.AddSpriteGlow(float64(bx), float64(by), 2.2, 1.8, petBugBody, 0.24)
	surface.PlotSpritePixelAlpha(float64(bx), float64(by), petBugCore, 1)
	surface.PlotSpritePixelAlpha(float64(bx), float64(by+1), petBugBody, 0.9)
	if wingUp {
		surface.PlotSpritePixelAlpha(float64(bx-1), float64(by-1), petBugWing, 0.9)
		surface.PlotSpritePixelAlpha(float64(bx+1), float64(by-1), petBugWing, 0.9)
	} else {
		surface.PlotSpritePixelAlpha(float64(bx-1), float64(by), petBugWing, 0.88)
		surface.PlotSpritePixelAlpha(float64(bx+1), float64(by), petBugWing, 0.88)
	}
}

func (p *PixelPet) renderParticles(surface SpriteSurfaceLike, floorSy int) {
	for i := range p.particles {
		pt := &p.particles[i]
		if pt.age < 0 {
			continue
		}
		life := pt.age / pt.ttl
		fade := math.Sin(math.Min(1, life) * math.Pi)
		if fade <= 0.05 {
			continue
		}

		px := jsRound(pt.sx)
		py := jsRound(float64(floorSy) + pt.sy)

		switch pt.kind {
		case PetParticleWisp:
			shimmer := 0.5 + 0.5*math.Sin(p.time*4.8+pt.phase)
			surface.PlotSpritePixelAlpha(float64(px), float64(py-2), petWispTip, fade*0.72)
			surface.PlotSpritePixelAlpha(float64(px), float64(py-1), petWispBody, fade*0.92)
			surface.PlotSpritePixelAlpha(float64(px-1), float64(py), petWispBody, fade*0.78)
			surface.PlotSpritePixelAlpha(float64(px), float64(py), art.LerpRGB(petWispBody, petWispCore, 0.65+shimmer*0.35), fade)
			surface.PlotSpritePixelAlpha(float64(px+1), float64(py), petWispBody, fade*0.78)
			surface.PlotSpritePixelAlpha(float64(px), float64(py+1), petWispTip, fade*0.68)
		case PetParticlePetal:
			col := petPetalA
			if math.Sin(p.time*4.0+pt.phase) > 0 {
				col = petPetalB
			}
			surface.PlotSpritePixelAlpha(float64(px), float64(py), col, fade*0.92)
			surface.PlotSpritePixelAlpha(float64(px+1), float64(py), petPetalA, fade*0.72)
		case PetParticleZzz:
			glyph := glyphZSmall
			if pt.large {
				glyph = glyphZLarge
			}
			drawBitmap(surface, px, py, glyph, petZzzRGB, fade*0.85)
		case PetParticleHeart:
			drawBitmap(surface, px, py, glyphHeart, petHeartRGB, fade*0.95)
		}
	}
}

func drawBitmap(surface SpriteSurfaceLike, px, py int, bitmap []string, rgb art.RGB, alpha float64) {
	for r := 0; r < len(bitmap); r++ {
		rowStr := bitmap[r]
		for c := 0; c < len(rowStr); c++ {
			if rowStr[c] == '1' {
				surface.PlotSpritePixelAlpha(float64(px+c), float64(py+r), rgb, alpha)
			}
		}
	}
}
