package main

// Shared game addresses and the world map overlay number. These were added
// with the party-following feature; that feature has been removed for now
// (its models could not be given the right facing/animation reliably), but
// worldMapOvl is still used by the world map code (wmgrid.go) and followAddrs
// by the ship/harbor code (harbor.go), so they stay here.

import "errors"

// worldMapOvl: the world map's overlay (area 3).
const worldMapOvl = 3

// followAddrs: fixed RAM addresses of a few game routines and of the party
// order. Only harbor.go still reads it (Party, for the ship-mode byte).
type followAddrs struct {
	Player, Lookup, Spawn, FieldPtr, Party, SetAnim uint32
	TexLoad                                         uint32
	FlagGet, Flag                                   uint32
	Mode                                            uint32
	LeadFlag, Here                                  uint32
}

func (r *ROM) followAddrs() (followAddrs, error) {
	switch ML.Code {
	case "BO5P":
		return followAddrs{0x21462c8, 0x2146468, 0x214c5c9, 0x20792fc, 0x207ddf2, 0x210f600, 0x210fca0, 0x200793c, 0, 0, 0, 0}, nil
	case "BO5E":
		return followAddrs{0x21461fc, 0x214639c, 0x214c4fd, 0x207923c, 0x207dd32, 0x210f540, 0x210fbe0, 0x2007900, 0, 0, 0, 0}, nil
	}
	return followAddrs{}, errors.New("unknown game version")
}
