package main

// Wall styles: walls drawn as lines (the tool “Mauer”) in the masonry of a
// town of the game, so that they run on into its houses: a triangle of the
// town's own walls and one of their tops give texture and its scale.

type wallStyle struct {
	ID, Ort   string
	Map       string
	Wall, Top int // source triangles (terrTex)
}

var wallStyles = []wallStyle{
	{"belinsk", "Belinsk", "brfn_town_1_a", 2472, 3559},
	{"kaocho", "Kaocho", "ccho_1", 5344, 5343},
	{"ayuthay", "Ayuthay", "ayty_center_a", 1202, 1453},
	{"passaj", "Passaj", "crid_town_1", 1634, 3176},
	{"tonfan", "Tonfan", "tnfn_town_1", 2972, 2986},
	{"yamata", "Yamata", "ymti_vlg_1", 773, 2149},
	{"rago", "Hafen von Rago", "urgo_town", 3396, 2824},
	{"terya", "Te Rya", "trya_vlg", 3331, 1973},
	{"champa", "Champa", "cmpa_1", 3643, 4633},
	{"harin", "Harin", "harn_vlg", 3432, 3454},
}

func wallStyleByID(id string) (wallStyle, bool) {
	for _, s := range wallStyles {
		if s.ID == id {
			return s, true
		}
	}
	return wallStyle{}, false
}

// styleTex gives the texture indices of a style's wall face and top in the
// terrain, adding them to its textures once.
func styleTex(spec *terrSpec, st wallStyle) (wall, top int) {
	wall, top = -1, -1
	for k, t := range spec.Texs {
		if t.Map == st.Map && t.Tri == st.Wall {
			wall = k
		}
		if t.Map == st.Map && t.Tri == st.Top {
			top = k
		}
	}
	if wall < 0 {
		wall = len(spec.Texs)
		spec.Texs = append(spec.Texs, terrTex{st.Map, st.Wall})
	}
	if top < 0 {
		top = len(spec.Texs)
		spec.Texs = append(spec.Texs, terrTex{st.Map, st.Top})
	}
	return wall, top
}

// wallStyleList: the styles for the builder.
func wallStyleList() []map[string]string {
	var out []map[string]string
	for _, s := range wallStyles {
		out = append(out, map[string]string{"id": s.ID, "ort": s.Ort})
	}
	return out
}
