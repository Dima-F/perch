package handler

import (
	"perch/internal/repository/sqlite"
)

type Handlers struct {
	Sessions    *SessionHandler
	Catches     *CatchHandler
	Locations   *LocationHandler
	Lures       *LureHandler
	LureModels  *LureModelHandler
	WaterBodies *WaterBodyHandler
	Brands      *BrandHandler
	FishSpecies *FishSpeciesHandler
	Blanks      *BlankHandler
	Reels        *ReelHandler
	BraidedLines *BraidedLineHandler
	Spools       *SpoolHandler
}

func New(
	sessions *sqlite.SessionsRepo,
	catches *sqlite.CatchesRepo,
	locations *sqlite.LocationsRepo,
	lures *sqlite.LuresRepo,
	lureModels *sqlite.LureModelsRepo,
	lureTypes *sqlite.LureTypesRepo,
	fishingTypes *sqlite.FishingTypesRepo,
	waterBodies *sqlite.WaterBodiesRepo,
	waterBodyTypes *sqlite.WaterBodyTypesRepo,
	brands *sqlite.BrandsRepo,
	fishSpecies *sqlite.FishSpeciesRepo,
	blanks *sqlite.BlanksRepo,
	blankTypes *sqlite.BlankTypesRepo,
	reels *sqlite.ReelsRepo,
	braidedLines *sqlite.BraidedLinesRepo,
	spools *sqlite.SpoolsRepo,
) *Handlers {
	return &Handlers{
		Sessions:    &SessionHandler{sessions: sessions, catches: catches, fishingTypes: fishingTypes, locations: locations},
		Catches:     &CatchHandler{catches: catches, sessions: sessions, locations: locations, lures: lures, fishSpecies: fishSpecies},
		Locations:   &LocationHandler{locations: locations, waterBodies: waterBodies},
		Lures:       &LureHandler{lures: lures, lureModels: lureModels},
		LureModels:  &LureModelHandler{lureModels: lureModels, lureTypes: lureTypes, brands: brands},
		WaterBodies: &WaterBodyHandler{waterBodies: waterBodies, waterBodyTypes: waterBodyTypes},
		Brands:      &BrandHandler{brands: brands},
		FishSpecies: &FishSpeciesHandler{fishSpecies: fishSpecies},
		Blanks:      &BlankHandler{blanks: blanks, blankTypes: blankTypes, brands: brands},
		Reels:        &ReelHandler{reels: reels, brands: brands},
		BraidedLines: &BraidedLineHandler{braidedLines: braidedLines, brands: brands},
		Spools:       &SpoolHandler{spools: spools, reels: reels, braidedLines: braidedLines},
	}
}
