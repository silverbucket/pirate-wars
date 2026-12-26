#!/bin/sh
# Cut the tavern's sounds from recordings of real pubs and glasses. All of them
# are CC0 on Freesound; assets/audio/CREDITS.md names each one. The clips are
# only trimmed, levelled and faded. Needs curl, ffmpeg and lame.
set -eu
out=${1:-assets/audio/effects}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cache=$HOME/.cache/pirate-wars
mkdir -p "$cache"

fetch() { # number_author
	file=$cache/${1%_*}.mp3
	if [ ! -s "$file" ]; then
		curl -fsSL "https://cdn.freesound.org/previews/$(echo "$1" | cut -c1-3)/$1-hq.mp3" -o "$tmp/$1"
		mv "$tmp/$1" "$file"
	fi
}
calc() { awk "BEGIN { printf \"%.3f\", $1 }"; }
encode() { # name kbps
	lame --quiet --noreplaygain --resample 48 -h -b "$2" "$tmp/$1.wav" "$out/$1.mp3"
}
# clip NAME SOURCE START SECONDS: one sound, brought up to just under -6 dBFS.
clip() {
	cut="atrim=$3:$(calc "$3 + $4"),asetpts=PTS-STARTPTS,highpass=f=70,aresample=48000,aformat=channel_layouts=stereo"
	top=$(ffmpeg -hide_banner -nostats -i "$cache/$2.mp3" -af "$cut,volumedetect" -f null - 2>&1 | sed -n 's/.*max_volume: \(.*\) dB/\1/p')
	gain=$(calc "-6.4 - ($top) + 5")
	ffmpeg -loglevel error -y -i "$cache/$2.mp3" -af "$cut,volume=${gain}dB,alimiter=limit=0.48:attack=1:release=40:level=0,afade=t=in:d=0.004,afade=t=out:st=$(calc "$4 * 0.6"):d=$(calc "$4 * 0.4")" "$tmp/$1.wav"
	encode "$1" 80
}

for source in 376456_4339600 178449_1540088 530228_9506552 635375_2345688 784218_4709749 218333_1480854 609679_13501801 428334_8617763; do
	fetch "$source" &
done
wait

# Two pubs at once, so that no one table can be followed. The last six seconds
# melt into the first six, and one more second repeats the start, as in main.go.
seconds=110
ffmpeg -loglevel error -y -ss 2 -i "$cache/376456.mp3" -ss 40 -i "$cache/178449.mp3" -filter_complex "
	[0]aresample=48000,aformat=channel_layouts=stereo,volume=0dB[near];
	[1]aresample=48000,aformat=channel_layouts=stereo,volume=2dB[far];
	[near][far]amix=2:normalize=0,highpass=f=110,lowpass=f=7000,atrim=0:$((seconds + 6)),asplit[x][y];
	[x]atrim=6:$((seconds + 6)),asetpts=PTS-STARTPTS[body];
	[y]atrim=0:6,asetpts=PTS-STARTPTS[head];
	[body][head]acrossfade=d=6:c1=qsin:c2=qsin,volume=-1dB,alimiter=limit=0.4:level=0,atrim=end_sample=$((seconds * 48000)),asplit[loop][again];
	[again]atrim=0:1,asetpts=PTS-STARTPTS[more];
	[loop][more]concat=n=2:v=0:a=1" "$tmp/crowd.wav"
encode crowd 64

clip glass-1 530228 1.46 1.1 # full pint glasses
clip glass-2 530228 6.87 1.1
clip glass-3 530228 25.69 1.1
clip glass-4 530228 29.41 1.1
clip glass-5 635375 2.57 1.2 # beer mugs
clip glass-6 635375 8.68 1.2
clip glass-7 635375 14.69 1.2
clip glass-8 635375 22.92 1.2
clip mug-1 784218 2.52 0.9 # a pint set down on wood
clip mug-2 784218 10.76 0.9
clip mug-3 784218 21.72 0.9
clip mug-4 218333 5.27 0.9
clip mug-5 218333 11.31 0.9
clip pour-1 609679 0.5 4.8
clip pour-2 428334 1.1 3.3
