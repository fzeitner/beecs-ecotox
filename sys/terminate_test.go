package sys

import (
	"testing"

	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
	"github.com/mlange-42/beecs/globals"
	"github.com/mlange-42/beecs/params"
	"github.com/stretchr/testify/assert"
)

func TestFixedTermination(t *testing.T) {
	world := ecs.NewWorld()

	ecs.AddResource(world, &params.Termination{MaxTicks: 10})
	ecs.AddResource(world, &resource.Tick{})
	ecs.AddResource(world, &globals.Stores{Honey: 1000})
	ecs.AddResource(world, &globals.InHive{})

	ecs.AddResource(world, &globals.PopulationStats{TotalPopulation: 100})

	termRes := resource.Termination{}
	ecs.AddResource(world, &termRes)

	term := FixedTermination{}

	term.Initialize(world)

	for i := 0; i < 9; i++ {
		term.Update(world)
	}
	assert.False(t, termRes.Terminate)

	term.Update(world)
	assert.True(t, termRes.Terminate)
}

func TestExtinctionTermination(t *testing.T) {
	world := ecs.NewWorld()

	ecs.AddResource(world, &params.Termination{OnExtinction: true})

	pop := globals.PopulationStats{TotalPopulation: 100}
	ecs.AddResource(world, &pop)

	stores := globals.Stores{Honey: 100.}
	ecs.AddResource(world, &stores)

	termRes := resource.Termination{}
	ecs.AddResource(world, &termRes)

	term := FixedTermination{}

	term.Initialize(world)

	for i := 0; i < 10; i++ {
		term.Update(world)
	}
	assert.False(t, termRes.Terminate)

	pop.TotalPopulation = 0
	term.Update(world)
	assert.True(t, termRes.Terminate)
}

func TestStarvationTermination(t *testing.T) {
	world := ecs.NewWorld()

	ecs.AddResource(world, &params.Termination{OnExtinction: true})
	ecs.AddResource(world, &globals.PopulationStats{TotalPopulation: 100})
	tick := resource.Tick{Tick: 1}
	ecs.AddResource(world, &tick)
	stores := globals.Stores{Honey: 1000}
	ecs.AddResource(world, &stores)
	inHive := globals.InHive{Workers: []int{10, 20}, Drones: []int{5}}
	ecs.AddResource(world, &inHive)

	termRes := resource.Termination{}
	ecs.AddResource(world, &termRes)

	term := FixedTermination{}
	term.Initialize(world)

	term.Update(world)
	assert.False(t, termRes.Terminate)
	assert.Equal(t, []int{10, 20}, inHive.Workers)

	// honey stores empty: all adult bees die and the run terminates
	stores.Honey = 0
	term.Update(world)
	assert.True(t, termRes.Terminate)
	assert.Equal(t, []int{0, 0}, inHive.Workers)
	assert.Equal(t, []int{0}, inHive.Drones)
}
