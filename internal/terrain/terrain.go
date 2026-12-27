package terrain

import (
	"image"
	"image/color"
	"pirate-wars/internal/common"
	"pirate-wars/internal/resources"
)

// Icon ideas
// Towns: ⩎
// Boats: ⏅ ⏏ ⏚ ⏛ ⏡ ⪮ ⩯ ⩠ ⩟ ⅏
// People: 옷

type Terrain struct {
	Cells [common.WorldCols][common.WorldRows]common.TerrainType
}

type TypeQualities struct {
	color        color.RGBA
	Passable     bool
	RequiresBoat bool
	tile         image.Image
}

// An array, since every pathfinding step reads it.
var TypeLookup = [...]TypeQualities{
	common.TerrainTypeDeepWater:    {color: color.RGBA{18, 43, 76, 255}, tile: resources.GetTerrainTile(common.TerrainTypeDeepWater), Passable: true, RequiresBoat: true},
	common.TerrainTypeOpenWater:    {color: color.RGBA{30, 72, 114, 255}, tile: resources.GetTerrainTile(common.TerrainTypeOpenWater), Passable: true, RequiresBoat: true},
	common.TerrainTypeShallowWater: {color: color.RGBA{64, 138, 164, 255}, tile: resources.GetTerrainTile(common.TerrainTypeShallowWater), Passable: true, RequiresBoat: true},
	common.TerrainTypeBeach:        {color: color.RGBA{218, 194, 144, 255}, tile: resources.GetTerrainTile(common.TerrainTypeBeach), Passable: true, RequiresBoat: false},
	common.TerrainTypeLowland:      {color: color.RGBA{92, 140, 78, 255}, tile: resources.GetTerrainTile(common.TerrainTypeLowland), Passable: true, RequiresBoat: false},
	common.TerrainTypeHighland:     {color: color.RGBA{168, 142, 78, 255}, tile: resources.GetTerrainTile(common.TerrainTypeHighland), Passable: true, RequiresBoat: false},
	common.TerrainTypeRock:         {color: color.RGBA{124, 128, 130, 255}, tile: resources.GetTerrainTile(common.TerrainTypeRock), Passable: true, RequiresBoat: false},
	common.TerrainTypePeak:         {color: color.RGBA{218, 214, 204, 255}, tile: resources.GetTerrainTile(common.TerrainTypePeak), Passable: false, RequiresBoat: false},
	common.TerrainTypeTown:         {color: color.RGBA{218, 86, 72, 255}, tile: resources.GetTerrainTile(common.TerrainTypeTown), Passable: true, RequiresBoat: false},
	common.TerrainTypeGhostTown:    {color: color.RGBA{124, 76, 74, 255}, tile: resources.GetTerrainTile(common.TerrainTypeGhostTown), Passable: true, RequiresBoat: false},
	common.TerrainTypeLowlandBrush: {},
}

func GetColor(tt common.TerrainType) color.RGBA {
	return TypeLookup[tt].color
}

func GetTile(tt common.TerrainType) image.Image {
	return TypeLookup[tt].tile
}

func IsPassable(tt common.TerrainType) bool {
	return TypeLookup[tt].Passable
}

func RequiresBoat(tt common.TerrainType) bool {
	return TypeLookup[tt].RequiresBoat
}
