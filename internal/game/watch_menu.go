package game

var watchRows = [...]struct {
	event watchEvent
	title string
	icon  menuIcon
}{
	{watchTraders, "A merchant comes into view", shipIcon},
	{watchPrizes, "You spot a merchant on a hunt", spyglassIcon},
	{watchPorts, "You pass a port", anchorIcon},
	{watchWind, "The wind changes your course", sailIcon},
	{watchPay, "The crew gets paid", coinIcon},
}

func (gs *GameState) watchKey(key string) {
	switch key {
	case "Escape", "W":
		gs.watchOpen = false
	case "ctrl+q":
		keyQuit(gs)
	}
}

// Show every alternative and leave the current order lit.
func orderButton(label string, selected bool, give func()) overlayAction {
	style := btnGhost
	if selected {
		style = btnPrimary
	}
	return overlayAction{label: label, style: style, do: give}
}

func (gs *GameState) watchScreen() overlayScreen {
	rows := []overlayRow{{kind: rowSection, text: "When the crew steers, which reports should stop the ship’s clock?"}}
	for _, row := range watchRows {
		mode := gs.watch.mode(row.event)
		setting := [...]string{
			watchAutomatic: gs.watchDefault(row.event),
			watchPause:     "Stop time and log it. Space resumes sailing.",
			watchNotify:    "Show a message and keep sailing.",
			watchLog:       "Write it in the log and keep sailing.",
			watchIgnore:    "Keep sailing without an alert.",
		}[mode]
		r := overlayRow{kind: rowCallout, height: 77, icon: row.icon, text: row.title, subtext: setting}
		for m := watchAutomatic; m <= watchIgnore; m++ {
			r.buttons = append(r.buttons, orderButton(m.String(), m == mode, func() { gs.watch[row.event] = m }))
		}
		rows = append(rows, r)
	}
	rows = append(rows,
		overlayRow{text: "The crew always reports arrivals and danger. Every payment goes in the log."},
		overlayRow{buttons: []overlayAction{{label: "Back to quarters (Esc)", style: btnGhost, do: func() { gs.watchOpen = false }}}},
	)
	return overlayScreen{icon: bellIcon, title: "Watch orders", subtitle: gs.flagshipLabel(), rows: rows}
}
