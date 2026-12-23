package game

import (
	"hash/crc32"
	"testing"
)

func BenchmarkNewState(b *testing.B) {
	for i := 0; i < b.N; i++ {
		newGameState()
	}
}

func BenchmarkGhostStep(b *testing.B) {
	gs := newGameState()
	gs.mode = chase
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gs.updateAllGhosts()
		gs.planAllGhosts()
	}
}

func BenchmarkSerialize(b *testing.B) {
	gs := newGameState()
	var buf [256]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gs.serFull(buf[:], 0)
	}
}

func BenchmarkPath(b *testing.B) {
	gs := newGameState()
	for name, target := range map[string]pos{"Adjacent": {23, 14}, "AcrossMaze": {1, 1}} {
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var scratch pathBuffer
				if len(gs.findLikelyPath(target.r, target.c, &scratch)) == 0 {
					b.Fatal(target)
				}
			}
		})
	}
}

// Replay 48 ghost steps without the ticker or network I/O.
func BenchmarkFrame(b *testing.B) {
	for _, tc := range []struct {
		name   string
		period uint8
	}{{"Default", initUpdatePeriod}, {"EveryTick", 1}} {
		b.Run(tc.name, func(b *testing.B) {
			gs := newGameState()
			gs.mode = scatter
			gs.updatePeriod = tc.period
			var buf [256]byte
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if gs.currTicks == 48*uint16(tc.period) {
					gs.resetAllGhosts()
					gs.currTicks = 0
					gs.modeSteps = modeDurations[scatter]
					gs.levelSteps = levelDuration
				}
				gs.advanceFrame(true)
				gs.serFull(buf[:], 0)
				gs.nextTick()
			}
			b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "frames/s")
		})
	}
}

// Checksum of the original engine's serialized opening at the default cadence.
func TestFrameReplay(t *testing.T) {
	gs := newGameState()
	gs.mode = scatter
	var buf [256]byte
	h := crc32.NewIEEE()
	for i := 0; i < 48*int(initUpdatePeriod); i++ {
		gs.advanceFrame(true)
		n := gs.serFull(buf[:], 0)
		h.Write(buf[:n])
		gs.nextTick()
	}
	if got := h.Sum32(); got != 0xc6519ef6 {
		t.Fatalf("replay checksum = %#x", got)
	}
}

func TestGhostCollisions(t *testing.T) {
	gs := newGameState()
	gs.frightenAllGhosts()
	gs.ghosts[red].loc = gs.pacmanLoc
	gs.ghosts[pink].loc = gs.pacmanLoc
	gs.checkCollisions()
	if gs.ghostCombo != 2 || gs.currScore != 3*comboMultiplier || !gs.ghosts[red].eaten || !gs.ghosts[pink].eaten {
		t.Fatal("simultaneous frightened collisions should award both combo scores")
	}
	gs.ghosts[orange].loc = gs.pacmanLoc
	gs.ghosts[orange].frightSteps = 0
	gs.checkCollisions()
	if gs.currLives != initLives-1 || !gs.pacmanLoc.isEmpty() || gs.ghostCombo != 0 || !gs.pauseOnUpdate {
		t.Fatal("death did not reset the board")
	}
}

func TestPath(t *testing.T) {
	gs := newGameState()
	var scratch pathBuffer
	if path := gs.findLikelyPath(23, 13, &scratch); path == nil || len(path) != 0 {
		t.Fatal("expected empty path at spawn")
	}
	if gs.findLikelyPath(0, 0, &scratch) != nil {
		t.Fatal("path into wall")
	}
	path := gs.findLikelyPath(1, 1, &scratch)
	prev := pos{23, 13}
	for _, step := range path {
		if gs.wallAt(step.r, step.c) || gs.distSq(prev.r, prev.c, step.r, step.c) != 1 {
			t.Fatalf("invalid step %v to %v", prev, step)
		}
		prev = step
	}
	if prev != (pos{1, 1}) || len(path) != 34 {
		t.Fatalf("unexpected route %v", path)
	}
	gs.pacmanLoc = *emptyLoc
	if gs.findLikelyPath(1, 1, &scratch) != nil {
		t.Fatal("path from empty location")
	}
}
