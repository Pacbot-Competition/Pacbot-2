package game

import "testing"

// Once the ghosts get angry (20 pellets left), they should stay in chase mode.
func TestAngryGhostsStayInChase(t *testing.T) {
	gs := newGameState()

	// The state right after Pacman eats the pellet that leaves 20 (collectPellet's anger branch)
	gs.numPellets = angerThreshold1
	gs.setMode(chase)
	gs.setModeSteps(modeDurations[chase])

	// Pacman waits at 20 pellets for longer than chase lasts
	for i := 0; i < int(modeDurations[chase])+10; i++ {
		gs.handleStepEvents()
	}
	if gs.getMode() != chase {
		t.Errorf("waiting at %d pellets: the ghosts left chase mode (mode %d)", angerThreshold1, gs.getMode())
	}

	// Pacman eats one more pellet, then waits a long time
	gs.numPellets = angerThreshold1 - 1
	for i := 0; i < 10000; i++ {
		gs.handleStepEvents()
	}
	if gs.getMode() != chase {
		t.Errorf("at %d pellets: the ghosts are stuck in mode %d (scatter is %d), not chase", angerThreshold1-1, gs.getMode(), scatter)
	}
}
