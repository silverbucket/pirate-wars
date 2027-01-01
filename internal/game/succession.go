package game

import (
	"fmt"
	"slices"
)

// ID is Home + 1. Zero reserves the original captain's portrait. Past
// deliveries and favors still count for the company, but grant XP only once.
type commandRecord struct {
	ID, StartingXP, PriorService, Share int
	FavorDone                           bool
}

func (c *shipCompany) knownCaptain(id int) bool {
	if id < 0 || id >= len(portraitStyles) {
		return false
	}
	return id == c.Command.ID || slices.ContainsFunc(c.Memorial, func(e memorialEntry) bool {
		return e.Post == "Captain" && e.Home+1 == id
	})
}

func (h *officer) fitToSucceed() bool {
	return h != nil && h.Profile.Health > boardingInjury && h.Profile.TreatBy == 0
}

func (c *shipCompany) successor() *officer {
	h := c.holder(firstMate)
	if !h.fitToSucceed() {
		return nil
	}
	return h
}

func (c *shipCompany) successionHint() string {
	if h := c.successor(); h != nil {
		return "Next captain · " + h.Name
	}
	return "Voyage ends without a fit First mate · Choose one in Crew (K)"
}

func (gs *GameState) loseCaptain() {
	c := &gs.company
	now := gs.clock.CurrentTick()
	name := c.Captain
	c.Memorial = append(c.Memorial, memorialEntry{Home: c.Command.ID - 1, Share: c.Command.Share, Tick: now, XP: c.captainXP(), Age: c.Profile.Age, Name: name, Background: c.Profile.Background, Post: "Captain", FavorDone: c.Command.FavorDone})
	gs.memorialIndex = len(c.Memorial) - 1
	gs.record(logEntry{Event: logEvent(name + " died of an untreated wound")})
	h := c.successor()
	if h == nil {
		gs.captainLost = true
		c.Profile.Health = 0
		c.Profile.Mortal = false
		c.Profile.TreatBy = 0
		gs.checkLoss()
		return
	}
	gs.resolvePromises(noPromise)
	next := *h
	i := slices.Index(c.Officers, next)
	c.Officers = slices.Delete(c.Officers, i, i+1)
	c.newCaptain(&next)
	c.Captain, c.Profile = next.Name, next.Profile
	c.Command = commandRecord{ID: next.Home + 1, Share: next.Share, StartingXP: next.XP, FavorDone: next.FavorDone}
	c.Command.PriorService = c.Deliveries + c.favors()
	gs.heroIndex = 0
	gs.preview = nil
	gs.takeHelm()
	if c.CaptainPlots && !c.captainCanPlot() {
		c.CaptainPlots = false
	}
	if gs.course.PortID != "" && !gs.canPlotPort() {
		gs.clearCourse()
	}
	msg := fmt.Sprintf("%s takes command · First mate vacant", c.Captain)
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{Reason: stopLoss, Text: msg})
	if gs.careerProgress() >= goalFor(c.Profile.Background).target {
		gs.unlockHardship()
	}
}
