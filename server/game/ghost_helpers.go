package game

import (
	"log"
	"math/rand"
)

/******************************** Ghost Resets ********************************/

// Respawn the ghost
func (g *ghostState) reset() {
	// If the ghost is inactive (in a game with fewer ghosts), skip
	if g.color >= numActiveGhosts {
		return
	}

	// Set the ghost to be trapped, spawning, and not frightened
	g.setSpawning(true)
	g.setTrappedSteps(ghostTrappedSteps[g.color])
	g.setFrightSteps(0)

	// Set the current ghost to be at an empty location
	g.loc.copyFrom(emptyLoc)

	/*
		Set the current location of the ghost to be its spawn point
		(or pink's spawn location, in the case of red, so it spawns in the box)
	*/
	g.nextLoc.copyFrom(ghostSpawnLocs[g.color])
}

/****************************** Ghost Respawning ******************************/

// Respawn the ghost
func (g *ghostState) respawn() {
	// If the ghost is inactive (in a game with fewer ghosts), skip
	if g.color >= numActiveGhosts {
		return
	}

	// Set the ghost to be eaten and spawning
	g.setSpawning(true)
	g.setEaten(true)

	// Set the current ghost to be at an empty location
	g.loc.copyFrom(emptyLoc)

	/*
		Set the current location of the ghost to be its spawn point
		(or pink's spawn location, in the case of red, so it spawns in the box)
	*/
	if g.color == red {
		g.nextLoc.updateCoords(ghostSpawnLocs[pink].getCoords())
	} else {
		g.nextLoc.updateCoords(ghostSpawnLocs[g.color].getCoords())
	}
	g.nextLoc.updateDir(up)
}

/******************** Ghost Updates (before serialization) ********************/

// Update the ghost's position
func (g *ghostState) update() {
	/*
		If the ghost is at the red spawn point and not moving downwards,
		we can mark it as done spawning
	*/
	if g.loc.collidesWith(ghostSpawnLocs[red]) && g.loc.getDir() != down {
		g.setSpawning(false)
	}

	// Set the ghost to be no longer eaten, if applicable
	if g.isEaten() {
		g.setEaten(false)
		g.setFrightSteps(0)
	}

	// Decrement the ghost's frightened steps count if necessary
	if g.isFrightened() {
		g.decFrightSteps()
	}

	// Copy the next location into the current location
	g.loc = g.nextLoc
}

/******************** Ghost Planning (after serialization) ********************/

// Plan the ghost's next move
func (g *ghostState) plan(gs *gameState) {
	// If the location is empty (i.e. after a reset/respawn), don't plan
	if g.loc.isEmpty() {
		return
	}

	// Determine the next position based on the current direction
	g.nextLoc.advanceFrom(&g.loc)

	// If the ghost is trapped, reverse the current direction and return
	if g.isTrapped() {
		g.nextLoc.updateDir(g.nextLoc.getReversedDir())
		g.decTrappedSteps()
		return
	}

	// Keep local copies of the fright steps and spawning variables
	frightSteps := g.getFrightSteps()
	spawning := g.isSpawning()

	// Decide on a target for this ghost, depending on the game mode
	var targetRow, targetCol int8

	// Capture the last unpaused current game mode (could be the current mode)
	mode := gs.getLastUnpausedMode()

	/*
		If the ghost is spawning in the ghost house, choose red's spawn
		location as the target to encourage it to leave the ghost house

		Otherwise: pick chase or scatter targets, depending on the mode
	*/
	if spawning && !g.loc.collidesWith(ghostSpawnLocs[red]) &&
		!g.nextLoc.collidesWith(ghostSpawnLocs[red]) {
		targetRow, targetCol = ghostSpawnLocs[red].getCoords()
	} else if mode == chase { // Chase mode targets
		targetRow, targetCol = gs.getChaseTarget(g.color)
	} else if mode == scatter { // Scatter mode targets
		targetRow, targetCol = ghostScatterTargets[g.color].getCoords()
	}

	// Preserve direction order to break ties. Only frightened ghosts
	// need the list of valid moves for random selection.
	reverse := g.nextLoc.getReversedDir()
	var choices [numDirs]uint8
	numValidMoves := 0
	bestDir := none
	bestDist := 0
	for dir := uint8(0); dir < numDirs; dir++ {
		if dir == reverse {
			continue
		}
		row, col := g.nextLoc.getNeighborCoords(dir)
		if gs.wallAt(row, col) && !(spawning && (gs.ghostSpawnAt(row, col) ||
			(row == ghostHouseExitRow && col == ghostHouseExitCol))) {
			continue
		}
		if frightSteps > 1 {
			choices[numValidMoves] = dir
		} else if dist := gs.distSq(row, col, targetRow, targetCol); bestDir == none || dist < bestDist {
			bestDir, bestDist = dir, dist
		}
		numValidMoves++
	}

	// Debug statement, in case a ghost somehow is surrounded by all walls
	if numValidMoves == 0 {
		row, col := g.nextLoc.getCoords()
		dir := g.nextLoc.getDir()
		log.Printf("\033[2m\033[36mWARN: %s has nowhere to go "+
			"(row = %d, col = %d, dir = %s, spawning = %t)\n\033[0m",
			ghostNames[g.color], row, col, dirNames[dir], spawning)
		return
	}

	if frightSteps > 1 {
		bestDir = choices[rand.Intn(numValidMoves)]
	}
	g.nextLoc.updateDir(bestDir)
}
