package game

import (
	"testing"

	"pirate-wars/internal/world"
)

func TestEveryViewHasControlsAndAnExit(t *testing.T) {
	keepView(t)
	for id, v := range views {
		if id == world.ViewTypeHeatMap { // Reserved slot, never opened.
			continue
		}
		ViewType = id
		if v.title == "" || v.keys == nil {
			t.Fatalf("view %d lacks a title or keys", id)
		}
		onMap := id == world.ViewTypeMainMap || id == world.ViewTypeMiniMap || id == world.ViewTypeExamine
		if hasOverlay() == onMap || (v.draw == nil) != (v.buttons == nil) || v.panel != nil && v.draw != nil {
			t.Fatalf("%s has inconsistent screen and button routing", v.title)
		}

		// Even a required choice must allow quitting and coming back to it.
		gs := &GameState{}
		if id != world.ViewTypeQuitConfirm {
			_, keys := gs.commandContext()
			gs.processInput("ctrl+q", keys)
			if ViewType != world.ViewTypeQuitConfirm || gs.quitReturnView != id {
				t.Fatalf("cannot quit from %s", v.title)
			}
		}
		_, keys := gs.commandContext()
		gs.processInput("Escape", keys)
		if ViewType != gs.quitReturnView {
			t.Fatalf("cancel from %s returned to view %d", v.title, ViewType)
		}
	}
}
