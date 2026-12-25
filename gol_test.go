package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"uk.ac.bris.cs/gameoflife/gol"
	"uk.ac.bris.cs/gameoflife/util"
)

// run with `make test`
func TestFinalBoard(t *testing.T) {
	for _, size := range []int{16, 64, 512} {
		for _, turns := range []int{0, 1, 100} {
			for _, threads := range []int{1, 4} {
				t.Run(fmt.Sprintf("%dx%d-%dturns-%dthreads", size, size, turns, threads), func(t *testing.T) {
					want := readBoard(t, size, turns)

					events := make(chan gol.Event, 1000)
					go gol.Run(gol.Params{
						Turns:       turns,
						Threads:     threads,
						ImageWidth:  size,
						ImageHeight: size,
					}, events, nil)

					var final *gol.FinalTurnComplete
					for event := range events {
						if e, ok := event.(gol.FinalTurnComplete); ok {
							final = &e
						}
					}
					if final == nil {
						t.Fatal("the game ended without a FinalTurnComplete event")
					}
					if final.CompletedTurns != turns {
						t.Errorf("completed %d turns, want %d", final.CompletedTurns, turns)
					}

					if len(final.Alive) != len(want) {
						t.Errorf("%d cells alive, want %d", len(final.Alive), len(want))
					}
					for _, cell := range final.Alive {
						if !want[cell] {
							t.Fatalf("cell %v is alive but should be dead", cell)
						}
					}
				})
			}
		}
	}
}

func readBoard(t *testing.T, size, turns int) map[util.Cell]bool {
	t.Helper()
	data, err := os.ReadFile(fmt.Sprintf("check/images/%dx%dx%d.pgm", size, size, turns))
	if err != nil {
		t.Fatal(err)
	}
	header := fmt.Sprintf("P5\n%d %d\n255\n", size, size)
	if !strings.HasPrefix(string(data), header) {
		t.Fatalf("unexpected PGM header")
	}
	alive := make(map[util.Cell]bool)
	for i, value := range data[len(header):] {
		if value == 255 {
			alive[util.Cell{X: i % size, Y: i / size}] = true
		}
	}
	return alive
}
