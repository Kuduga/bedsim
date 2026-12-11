package bedsim

import (
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/world"
)

// bambooBlock returns a block for the bamboo test. Venity's dragonfly fork does not implement bamboo, so a
// plain solid block stands in for it there; the test only checks that ordinary collision simulation is used.
func bambooBlock() world.Block { return block.Stone{} }
