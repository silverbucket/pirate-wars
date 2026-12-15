package main

var watchRows = [...]struct {
	event      watchEvent
	key, title string
	icon       menuIcon
}{
	{watchTraders, "1", "Merchants while sailing or avoiding contact", shipIcon},
	{watchPrizes, "2", "Merchants while hunting", spyglassIcon},
	{watchPorts, "3", "Passing a port", anchorIcon},
	{watchWind, "4", "Course change after a wind shift", sailIcon},
	{watchPay, "5", "Crew paid", coinIcon},
}

func (gs *GameState) watchKey(key string) {
	switch key {
	case "Escape", "W":
		gs.watchOpen = false
	case "ctrl+q":
		keyQuit(gs)
	default:
		for _, row := range watchRows {
			if row.key == key {
				gs.watch.cycle(row.event)
				return
			}
		}
	}
}

func (gs *GameState) watchScreen() overlayScreen {
	rows := []overlayRow{
		{kind: rowSection, text: "While the crew steers"},
		{text: "Choose how the crew should respond. Each button shows the next order you can give."},
	}

	for _, row := range watchRows {
		mode := gs.watch.mode(row.event)
		setting := [...]string{
			watchPause:  "Pause time and log the event. Press Space to resume.",
			watchNotify: "Show a banner and keep sailing.",
			watchLog:    "Record the event in the log without interrupting the voyage.",
			watchIgnore: "Keep sailing without an alert.",
		}[mode]
		if mode == watchAutomatic {
			setting = gs.watchDefault(row.event)
		}
		cycle := func() { gs.watch.cycle(row.event) }
		rows = append(rows, overlayRow{
			kind: rowCallout, height: 68, icon: row.icon, text: row.title,
			subtext: setting, cardAction: cycle,
			buttons: []overlayAction{{label: "Set to " + mode.next().String() + " (" + row.key + ")", do: cycle}},
		})
	}
	rows = append(rows,
		overlayRow{text: "Arrivals and safety warnings always stay on. Pay stays in the log."},
		overlayRow{buttons: []overlayAction{{label: "Back (Esc/W)", style: btnGhost, do: func() { gs.watchOpen = false }}}},
	)
	return overlayScreen{icon: bellIcon, title: "Captain's Quarters", subtitle: "Watch orders", rows: rows}
}
