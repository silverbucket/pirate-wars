package game

// Some captains and officials keep one face for a whole career. Their IDs lie
// beyond any officer's.
const (
	bobbinFace = 1000 + iota
	bellFace
)

// friendFaces lists each painting by preference, counted 25 to a sheet.
// Red hair for Bobbin. A quill behind the ear for Bell.
var friendFaces = [...][]int{
	{101, 121, 71, 106, 53}, // Bobbin
	{27, 35, 140, 147, 38},  // Bell
}

// castFriends picks after the crew, so no officer ever loses a face.
func (gs *GameState) castFriends(used map[int]bool) {
	for i, cells := range friendFaces {
		pick := cells[0]
		for _, cell := range cells {
			if !used[cell] {
				pick = cell
				break
			}
		}
		gs.portraits[bobbinFace+i] = pick
		used[pick] = true
	}
}

// aFlag reads naturally before a nation's name.
func aFlag(flag string) string {
	if flag == "English" {
		return "an " + flag
	}
	return "a " + flag
}
