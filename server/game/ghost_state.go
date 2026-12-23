package game

// Enum-like declaration to hold the ghost colors
const (
	red       uint8 = 0
	pink      uint8 = 1
	cyan      uint8 = 2
	orange    uint8 = 3
	numColors uint8 = 4
)

/*
The number of "active" ghosts (the others are invisible and don't affect
the progression of the game)
*/
var numActiveGhosts uint8 = 4

// Configure the number of active ghosts
func ConfigNumActiveGhosts(_numActiveGhosts uint8) {
	numActiveGhosts = _numActiveGhosts
}

// Names of the ghosts (not the nicknames, just the colors, for debugging)
var ghostNames [numColors]string = [...]string{
	"red",
	"pink",
	"cyan",
	"orange",
}

/*
An object to keep track of the location and attributes of a ghost
*/
type ghostState struct {
	loc          locationState // Current location
	nextLoc      locationState // Planned location (for next update)
	color        uint8
	trappedSteps uint8
	frightSteps  uint8
	spawning     bool // Flag set when spawning
	eaten        bool // Flag set when eaten and returning to ghost house
}

// Create a new ghost state with given location and color values
func newGhostState(_color uint8) ghostState {
	// Ghost state object
	g := ghostState{
		loc:          *emptyLoc,
		nextLoc:      *ghostSpawnLocs[_color],
		color:        _color,
		trappedSteps: ghostTrappedSteps[_color],
		frightSteps:  0,
		spawning:     true,
		eaten:        false,
	}

	// If the color is greater than the number of active ghosts, hide this ghost
	if _color >= numActiveGhosts {
		g.nextLoc = *emptyLoc
	}

	// Return the ghost state
	return g
}

/*************************** Ghost Frightened State ***************************/

// Set the fright steps of a ghost
func (g *ghostState) setFrightSteps(steps uint8) {
	g.frightSteps = steps
}

// Decrement the fright steps of a ghost
func (g *ghostState) decFrightSteps() {
	g.frightSteps--
}

// Get the fright steps of a ghost
func (g *ghostState) getFrightSteps() uint8 {
	// Return the current fright steps
	return g.frightSteps
}

// Check if a ghost is frightened
func (g *ghostState) isFrightened() bool {
	// Return whether there is at least one fright step left
	return g.frightSteps > 0
}

/****************************** Ghost Trap State ******************************/

// Set the trapped steps of a ghost
func (g *ghostState) setTrappedSteps(steps uint8) {
	g.trappedSteps = steps
}

// Decrement the trapped steps of a ghost
func (g *ghostState) decTrappedSteps() {
	g.trappedSteps--
}

// Check if a ghost is trapped
func (g *ghostState) isTrapped() bool {
	// Return whether there is at least one fright step left
	return g.trappedSteps > 0
}

/**************************** Ghost Spawning State ****************************/

// Set the ghost spawning flag
func (g *ghostState) setSpawning(spawning bool) {
	g.spawning = spawning
}

// Check if a ghost is spawning
func (g *ghostState) isSpawning() bool {
	// Return the current ghost spawning flag
	return g.spawning
}

/****************************** Ghost Eaten Flag ******************************/

// Set the ghost eaten flag
func (g *ghostState) setEaten(eaten bool) {
	g.eaten = eaten
}

// Check if a ghost is eaten
func (g *ghostState) isEaten() bool {
	// Return the current ghost eaten flag
	return g.eaten
}
