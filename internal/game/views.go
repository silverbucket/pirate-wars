package game

import (
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// A view uses the map and action bar by default. Menus supply panel content,
// while full-window views own both their drawing and their buttons.
type viewSpec struct {
	title   string
	keys    func(*GameState) KeyMap
	panel   func(*GameState) overlayScreen
	draw    func(*GameState, *ebiten.Image)
	buttons func(*GameState) []button
}

func fixedKeys(keys func() KeyMap) func(*GameState) KeyMap {
	return func(*GameState) KeyMap { return keys() }
}

func menuView(title string, keys func() KeyMap, panel func(*GameState) overlayScreen) viewSpec {
	return viewSpec{title: title, keys: fixedKeys(keys), panel: panel}
}

// Bind after package initialization because key handlers can rebuild the bar,
// which in turn looks up the active view.
var views [world.ViewTypeDeeds + 1]viewSpec

func init() {
	views = [len(views)]viewSpec{
		world.ViewTypeMainMap:     {title: "Sailing", keys: fixedKeys(sailingKeyMap)},
		world.ViewTypeMiniMap:     {title: "MiniMap", keys: fixedKeys(miniMapKeyMap)},
		world.ViewTypeExamine:     {title: "Examine", keys: fixedKeys(examineKeyMap)},
		world.ViewTypeOptions:     {title: "Options", keys: fixedKeys(optionsKeys), draw: (*GameState).drawOptions, buttons: (*GameState).optionsButtons},
		world.ViewTypeTitle:       {title: "Pirate Wars", keys: (*GameState).titleKeys, draw: (*GameState).drawSplash, buttons: (*GameState).titleButtons},
		world.ViewTypeBattle:      {title: "Battle", keys: (*GameState).duelKeyMap, draw: (*GameState).drawDuel, buttons: (*GameState).duelButtons},
		world.ViewTypeBrawl:       {title: "Mutiny on deck", keys: (*GameState).brawlKeys, draw: (*GameState).drawBrawl, buttons: (*GameState).brawlButtons},
		world.ViewTypeBeach:       {title: "Your beach", keys: (*GameState).beachKeys, draw: (*GameState).drawBeach, buttons: (*GameState).beachButtons},
		world.ViewTypeShips:       {title: "Your ships", keys: (*GameState).shipsKeyMap, draw: (*GameState).drawShips, buttons: (*GameState).shipsButtons},
		world.ViewTypeScene:       {title: "Scene", keys: fixedKeys(sceneKeyMap), draw: (*GameState).drawScene, buttons: (*GameState).sceneButtons},
		world.ViewTypeOffshore:    menuView("Offshore trade", offshoreKeys, (*GameState).offshoreScreen),
		world.ViewTypeDiversion:   menuView("Change course", diversionKeys, (*GameState).diversionScreen),
		world.ViewTypePetition:    menuView("Petition", petitionKeys, (*GameState).petitionScreen),
		world.ViewTypeToll:        menuView("Pirate alongside", tollKeys, (*GameState).tollScreen),
		world.ViewTypeDock:        menuView("Dock", dockKeyMap, (*GameState).dockOverlayScreen),
		world.ViewTypeHail:        menuView("Hail", hailKeyMap, (*GameState).hailOverlayScreen),
		world.ViewTypeVoyage:      menuView("Voyage", voyageKeyMap, (*GameState).voyageScreen),
		world.ViewTypeCrew:        menuView("Crew", crewKeyMap, (*GameState).crewScreen),
		world.ViewTypeCreator:     menuView("Create captain", creatorKeyMap, (*GameState).creatorScreen),
		world.ViewTypeCareers:     menuView("Captains", careersKeyMap, (*GameState).careersScreen),
		world.ViewTypeCareer:      menuView("Career", careerKeyMap, (*GameState).careerScreen),
		world.ViewTypeDeeds:       menuView("Your deeds", deedsKeyMap, (*GameState).deedsScreen),
		world.ViewTypeMutiny:      menuView("Mutiny", mutinyKeyMap, (*GameState).mutinyScreen),
		world.ViewTypeLoss:        menuView("Voyage lost", lossKeyMap, (*GameState).lossScreen),
		world.ViewTypeLog:         menuView("Captain's log", logKeyMap, (*GameState).logScreen),
		world.ViewTypeHelp:        menuView("Help", helpKeyMap, (*GameState).helpOverlayScreen),
		world.ViewTypeQuitConfirm: menuView("Quit", quitConfirmKeyMap, (*GameState).quitConfirmScreen),
	}
}

func hasOverlay() bool {
	v := views[ViewType]
	return v.panel != nil || v.draw != nil
}

func (gs *GameState) currentOverlayScreen() overlayScreen {
	if panel := views[ViewType].panel; panel != nil {
		return panel(gs)
	}
	return overlayScreen{}
}

func (gs *GameState) commandContext() (string, KeyMap) {
	v := views[ViewType]
	title := v.title
	if ViewType == world.ViewTypeExamine {
		title = examineActionBarLabel(ExamineData.GetFocusedEntity())
	}
	return title, v.keys(gs)
}
