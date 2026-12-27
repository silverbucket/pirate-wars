package player

import "pirate-wars/internal/economy"

// Hold tracks the player's gold and cargo.
type Hold struct {
	Gold  int
	Cargo economy.CargoHold
}

func NewHold(cfg economy.Config) Hold {
	return Hold{
		Gold:  cfg.StartingGold,
		Cargo: economy.NewCargoHold(cfg.CargoCapacity),
	}
}
