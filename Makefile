
.DEFAULT_GOAL := build

.PHONY: assets
# STYLE grades the sheet; see scripts/build-tileset64 (none|harbor|retro|chart).
STYLE ?= harbor
assets:
	go run ./scripts/build-tileset64 -style $(STYLE)
	go run ./scripts/bundle-tileset assets/pirate-wars-tileset-64.png internal/resources/resources.go

.PHONY: icons
icons:
	for s in 32 64 256; do rsvg-convert -w $$s -h $$s assets/icon.svg -o assets/icon-$$s.png; done

SOUNDFONT = $(HOME)/.cache/pirate-wars/MuseScore_General.sf2

.PHONY: music
# Rebuild the music and effects in assets/audio. Needs fluidsynth, lame and ffmpeg.
music: $(SOUNDFONT)
	go run ./scripts/build-music -out assets/audio
	sh scripts/build-music/recordings.sh

# 216 MB of recorded instruments. The game doesn't need them.
$(SOUNDFONT):
	mkdir -p $(@D)
	curl -fL https://ftp.osuosl.org/pub/musescore/soundfont/MuseScore_General/MuseScore_General.sf2 -o $@.part
	mv $@.part $@

.PHONY: test
test:
	sh scripts/test.sh

# Part of test. The simulations can pass Go's 10-minute limit on a starved machine.
.PHONY: test-battle
test-battle:
	go test -v -timeout 30m ./internal/battle

# Slower than test, and writes c.out.
.PHONY: coverage
coverage:
	COVER=1 sh scripts/test.sh

.PHONY: coverage-report-html
coverage-report-html: coverage
	go tool cover -html=c.out

.PHONY: coverage-report-text
coverage-report-text: coverage
	go tool cover -func=c.out

.PHONY: build
build:
	go build

.PHONY: play-siege
play-siege:
	go run . -trial docs/plan/evidence/cf-1-coral-gate.sav

.PHONY: play-runner
play-runner:
	go run . -trial docs/plan/evidence/wp-8-north.sav

.PHONY: play-escort
play-escort:
	go run . -trial docs/plan/evidence/wp-8-flank.sav -escort

.PHONY: play-crossing
play-crossing:
	go run . -trial docs/plan/evidence/wp-8-flank.sav

.PHONY: play-crown-reef play-bitter-bay
play-crown-reef play-bitter-bay:
	go run . -trial docs/plan/evidence/wp-8-$(@:play-%=%).sav

.PHONY: play-flank
play-flank:
	go run . -trial docs/plan/evidence/wp-8-convoy.sav

.PHONY: play-patrol
play-patrol:
	go run . -trial docs/plan/evidence/wp-8-patrol.sav

.PHONY: play-hunter
play-hunter:
	go run . -trial docs/plan/evidence/wp-7-hunter.sav

.PHONY: play-approach
play-approach:
	go run . -trial docs/plan/evidence/cf-8-approach.sav

.PHONY: play-settlement play-restoration
play-settlement:
	go run . -trial docs/plan/evidence/cf-8-sable-cove.sav

play-restoration:
	go run . -trial docs/plan/evidence/cf-8-restoration.sav

.PHONY: play-renown
play-renown:
	@echo "Press Enter to raise the strongbox, then Space to sail. Press Enter until the navigator has finished. V then C opens your career, and D lists your deeds."
	go run . -trial docs/plan/evidence/ca-6-renown.sav

.PHONY: play-forty play-last-year
play-forty:
	@echo "Press Space and wait two days for your 40th birthday. Then Enter to dock, and S for the shipyard. K, C, Y shows your years."
	go run . -trial docs/plan/evidence/ca-8-forty.sav

play-last-year:
	@echo "Press V, C to read how long you have. Then Space, wait two days, and Enter to dock."
	go run . -trial docs/plan/evidence/ca-8-last-year.sav

.PHONY: play-ashore
play-ashore:
	@echo "Press V, C, then Y to think about coming ashore. Name a last voyage, or stop and read your ending."
	go run . -trial docs/plan/evidence/ca-7-ashore.sav

.PHONY: play-campaign
play-campaign:
	go run . -trial docs/plan/evidence/coral-campaign.sav

.PHONY: play-blockade
play-blockade:
	go run . -trial docs/plan/evidence/cf-1c-blockade.sav

BRIG_PLAY_TARGETS = play-shared-buyer play-tern-trade play-fleet-season-two play-fleet-next-job play-fleet-rendezvous play-fleet-payday play-fleet-season play-brig-freight play-brig-start play-brig-earned play-brig-challenge play-brig-surrender
.PHONY: $(BRIG_PLAY_TARGETS)
play-shared-buyer: hint = Press Enter to dock, then Y and J to compare both timber sales. Press E to skip the purchase and sail with the letter, or Q to spend 21g and order Tern home after selling, then E to sail. At Cape Finch, sell your timber first or wait offshore for Crowther.
play-tern-trade: hint = Press Enter to dock at Tern Haven, then Y and J to hear Crowther’s offer. Press I to buy the rum for your brig, then E to sail with the 13g letter or J to hear the timber offer. Q buys the offered load for Tern and orders her home after selling. J buys it and orders her to wait. E sails with the letter. Escape declines an offer.
play-fleet-season-two: hint = Press Enter to deliver the letter, then V to see both sloops. Tap Tern (F) to send a hand or Constant Anne (E) to hire. Enter confirms. Escape reconsiders. J takes the Cape Finch letter and sails.
play-fleet-next-job: hint = Press Enter to dock at Red Bluff, then Y and J to hear Gladwin’s offer. Spend 32g on the rum and have him wait at Heron Bay (J) or come home (Q). Escape declines the offer. After either order, E sails with the letter.
play-fleet-rendezvous: hint = Press Enter to deliver the Windward letter. Press Y to find Unicorn, then E to take the next letter and sail or U to sail without it.
play-fleet-payday: hint = Press Y then J to hear Gladwin’s prices. Compare loads with V. After the sale, should he return to Red Bluff (Q) or wait at Needle Rock (J)? Take back the other load with L.
play-fleet-season: hint = Press Y to meet the shipwright. Press R to pay 8g for repairs, then H to load the rum. Use T for delivery only, or O to appoint Gladwin and J to hear his offer. Press J again to send him to sell the rum.
play-brig-freight: hint = Press Enter to dock. Compare loads with R and press B to buy both and sail. Dock with Enter and sell with R. Press N to sail on.
play-brig-challenge: hint = The game opens paused. Press H to hail Anne March. Choose Demand ship, then Battle to fight.
play-brig-surrender: hint = Press Enter until the choices appear, then 4 to take the brig and C to command her.
play-brig-start: hint = Press Enter to dock and V to inspect the brig. Press J to sail with the first letter.
play-brig-earned: hint = Press Enter to dock and V to inspect the brig. Preview with F or E, confirm with Enter and sail with J.
$(BRIG_PLAY_TARGETS): play-%: docs/plan/evidence/%.sav
	@echo "$(hint)"
	go run . -trial $<

.PHONY: clean
clean:
	go clean
	rm -f c.out

.PHONY: package
package:
	sh scripts/package.sh

.PHONY: package-web
package-web:
	GOOS=js GOARCH=wasm sh scripts/package.sh

.PHONY: package-windows
package-windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 sh scripts/package.sh

# Build the browser version and serve it to this computer only.
.PHONY: play-web
play-web: package-web
	go run ./scripts/web

# Storage rules under Node, then the packaged game in a real Chrome.
.PHONY: test-web
test-web: package-web
	GOOS=js GOARCH=wasm go test -count=1 -exec "$$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./internal/storage
	PIRATE_WARS_WEB="$(CURDIR)/dist/pirate-wars-web.zip" go test -v -count=1 ./scripts/web
