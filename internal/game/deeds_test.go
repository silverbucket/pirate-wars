package game

import (
	"encoding/json"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestDeliveryReadersAcrossReload(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("J")
	port := gs.markedPort()
	reward := gs.job.reward
	gs.closeDock()
	gold := gs.hold.Gold
	score := gs.standing(port.GetFlag()).Score
	xp := gs.company.hero(0).XP
	gs.enterDock(port)
	gs.closeDock()
	raw, err := json.Marshal(gs.snapshot())
	if err != nil {
		t.Fatal(err)
	}
	data, err := encodeCareer(gs.header("manual"), raw)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := gs.readVoyage(data)
	if err != nil {
		t.Fatal(err)
	}
	loaded.enterDock(loaded.towns.GetByID(port.GetID()))
	loaded.finishDeeds()
	for _, v := range []*GameState{gs, loaded} {
		if v.hold.Gold != gold+reward || v.standing(port.GetFlag()).Score != score+4 || v.company.Deliveries != 1 || v.company.hero(0).XP != xp+1 || v.progress.LastDeed != 1 || len(v.deeds) != 0 {
			t.Fatalf("delivery did not settle once: %dg, standing %d, %d deliveries, %d XP, %+v", v.hold.Gold, v.standing(port.GetFlag()).Score, v.company.Deliveries, v.company.hero(0).XP, v.progress)
		}
		if len(v.history) != 2 || v.history[1].Event != paidLetter || v.history[1].PortID != port.GetID() || v.history[1].Gold != reward {
			t.Fatalf("delivery log %+v", v.history)
		}
	}
	loaded.collectStops = true
	loaded.happened(Deed{Kind: deliveredLetter, Port: port.GetID(), Flag: port.GetFlag(), Amount: 8})
	if len(loaded.deeds) != 1 || loaded.deeds[0].ID != 2 || loaded.company.Deliveries != 1 {
		t.Fatal("reused a deed ID or read a deed before tick end")
	}
	loaded.finishDeeds()
	loaded.finishDeeds()
	if loaded.company.Deliveries != 2 || len(loaded.history) != 3 {
		t.Fatal("settled a tick twice or missed it")
	}
}

func TestLegacyCareerOutlivesLog(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	save := gs.snapshot()
	save.Progress = nil
	port := gs.towns.GetTowns()[0].GetID()
	save.History = []logEntry{{Event: paidLetter}, {Event: soldCargo, PortID: port, Quantity: 2}, {Event: smuggledCargo, Quantity: contrabandLot}}
	for range maxLogEntries {
		save.History = append(save.History, logEntry{Event: "Later"})
	}
	for range 2 {
		v, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		if len(v.history) != maxLogEntries || v.history[0].Event != "Later" || v.company.Deliveries != 1 || len(v.progress.SalePorts) != 1 || v.progress.SalePorts[0] != port || v.progress.Smuggled != contrabandLot {
			t.Fatal("log trimming lost career evidence", v.progress)
		}
		v.record(logEntry{Event: "Next"})
		if len(v.history) != maxLogEntries || v.history[maxLogEntries-1].Event != "Next" {
			t.Fatal("log did not keep the latest entries")
		}
		save = v.snapshot()
	}
}
