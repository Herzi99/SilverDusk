package main

// Kalay main map, second approach: own layout (Kalay_Entwurf_Stadtplan.png),
// own ground, fountain, canal and quay from the terrain generator; original
// DD pieces only as single buildings and props (no floors of other towns).

import "math"

type kalay2 struct{}

// floors, rocks and edges of the source towns: never copied
var kGroundTex = []string{"hrp_jimen01", "hrp_jimen02", "hrp_jimen03", "hrp_jimen04",
	"hrp_jimen06", "hrp_jimen07", "hrp_jimen08", "hrp_g_edge01", "hrp_g_edge02",
	"hrp_gwall01", "hrp_rock01", "hrp_road01", "hrp_renga01", "hrp_renga02",
	"hrp_renga03", "hrp_kusa01", "en_f_line01", "hrp_rwall02"}

const kPlazaX, kPlazaZ = 0.0, -6.0

// building catalogue: rectangle of the source map, its ground height,
// collision as a share of the footprint (0: walk through)
type kBuild struct {
	name           string
	src            string
	x0, z0, x1, z1 float64
	gy             float64
	block          float64
	ax, az         float64  // anchor (0,0: centre of the rectangle)
	texs           []string // only these textures (empty: all but ground)
	close          bool     // a house: close its walls (houseclose.go, off)
	turn           bool     // may be turned: pieces that look right from all sides, and the stand and the tent
	ground         []string // more floor textures of the source to leave out
	flatGround     bool     // leave out flat triangles at the ground height (bauset.go)
	art            string   // fits a kind of area: "hoehle", "ruine" ("" towns)
	gruppe         string   // the catalogue group it is listed in ("": its place)
}

var kB = map[string]kBuild{
	"hausA":   {name: "Haus mit Dachterrasse", src: "hrpr_town_1a", x0: -19, z0: -11, x1: -12, z1: -3, gy: 3, block: 0.8},
	"hausB":   {name: "Haus mit Arkade", src: "hrpr_town_1a", x0: -11, z0: -11, x1: -3.5, z1: -3.5, gy: 1, block: 0.8},
	"hausC":   {name: "Eckhaus", src: "hrpr_town_1a", x0: -19, z0: 0.5, x1: -11.5, z1: 8.5, gy: 2, block: 0.8},
	"hausD":   {name: "Haus mit Bogen", src: "hrpr_town_1a", x0: -9.5, z0: 2, x1: -1.5, z1: 10, gy: 1, block: 0.8},
	"hausE":   {name: "Laden mit Teppich", src: "hrpr_town_1a", x0: 1, z0: -11, x1: 8.5, z1: -3.5, gy: 1, block: 0.8},
	"hausF":   {name: "Haus mit Fenstern", src: "hrpr_town_1a", x0: 2.5, z0: 2, x1: 10.5, z1: 10, gy: 1, block: 0.8},
	"hausG":   {name: "Säulenhaus", src: "hrpr_town_1a", x0: 7, z0: -8.5, x1: 14.5, z1: -1, gy: 1, block: 0.8},
	"kuppel1": {name: "Kuppelhaus", src: "hrpr_town_2a", x0: -8.5, z0: -8.5, x1: 0.5, z1: 0.5, gy: -1, block: 0.7},
	"kuppel2": {name: "Kuppelhaus 2", src: "hrpr_town_2a", x0: -8.5, z0: -0.5, x1: 0.5, z1: 8.5, gy: -1, block: 0.7},
	"kuppel3": {name: "Kuppelhaus 3", src: "hrpr_town_2a", x0: 1.5, z0: 3.5, x1: 10.5, z1: 12.5, gy: -1, block: 0.7},
	"halle":   {name: "Große Halle (Palasttor)", src: "hrpr_town_2a", x0: -7.5, z0: -21.5, x1: 7.5, z1: -11.5, gy: -1, block: 0.7},
	// the stall is built from all sides (awning, posts, counter, bucket):
	// only its own textures, not the wall behind it in Harapa
	"stand": {name: "Marktstand", src: "hrpr_town_1a", x0: -7, z0: -5.2, x1: -2.8, z1: -2.4, gy: 1, block: 0.6,
		texs: []string{"hrp_obj01", "hrp_pillar01", "hrp_tento01", "hrp_rope", "kanban", "hrp_jyutan"}, turn: true},
	// the tent is built from all sides as well (cloth, sign, torches)
	"zelt": {name: "Zelt", src: "hrpr_town_1a", x0: 20.5, z0: -2, x1: 25.5, z1: 3, gy: 0, block: 0.5,
		texs: []string{"gk_huda2", "hrp_torch01", "hrp_uranai_tento"}, turn: true},
	"palme": {name: "Palme", src: "cmpa_1", x0: -17.8, z0: -14.8, x1: -14.2, z1: -10.8, gy: 0, block: 0.15, ax: -16.5, az: -13,
		texs: []string{"yashi_16c", "yasi_leaf_16c", "miki_16c"}, turn: true},
	// trees (side views checked): firs, a leafy tree, bare trees
	"tanne_schnee": {name: "Tanne mit Schnee", src: "trya_vlg", x0: -20.5, z0: -0.5, x1: -16.8, z1: 3.8, gy: 4.9, block: 0.15,
		texs: []string{"trya_tree", "trya_tree_b"}, turn: true},
	"tanne": {name: "Tanne", src: "oha_ent_a", x0: -4.3, z0: -10.5, x1: -0.7, z1: -6.6, gy: 2, block: 0.15,
		texs: []string{"wdmn_tree_mono"}, turn: true},
	"laubbaum": {name: "Laubbaum", src: "ymti_vlg_1", x0: 19.2, z0: 4.9, x1: 23.9, z1: 9.6, gy: 0, block: 0.15,
		texs: []string{"leaf01", "leaf02", "leaf03", "leaf04", "wood_01"}, turn: true},
	"baum_kahl": {name: "Kahler Baum", src: "hrpr_town_1a", x0: 12.5, z0: 8.3, x1: 16.3, z1: 10.9, gy: 0, block: 0.15,
		texs: []string{"hrp_tree01"}, turn: true},
	"baum_kahl_schnee": {name: "Kahler Baum mit Schnee", src: "hksi_srin_1", x0: -15.6, z0: -8.5, x1: -13.4, z1: -6.5, gy: 0, block: 0.15,
		texs: []string{"tree_k"}, turn: true},
	"ziehbrunnen": {name: "Ziehbrunnen", src: "crma_vlg_1", x0: 23.5, z0: -3, x1: 27.5, z1: 0, gy: -1, block: 0.9, ax: 25.5, az: -1.5,
		texs: []string{"well", "well_ki", "well_ki02", "rope"}, turn: true},
	"fackel": {name: "Fackel", src: "hrpr_town_1a", x0: 10.5, z0: 9.9, x1: 12.5, z1: 11.5, gy: 0, turn: true},
	// furniture for rooms (Gebietsart "innen"), from a house of Tonfon
	"bett": {name: "Bett", src: "tnfn_ph_1", x0: -23.1, z0: -14.7, x1: -18.9, z1: -11.9, gy: 0, block: 0.8,
		texs: []string{"tnfn_r_bed_a", "tnfn_c_bed_a", "tnfn_r_komono"}, art: "innen"},
	"tisch": {name: "Tisch", src: "tnfn_ph_1", x0: 18.9, z0: -12.1, x1: 21.1, z1: -9.9, gy: 0, block: 0.8,
		texs: []string{"tnfn_c_table2", "tnfn_r_komono"}, art: "innen"},
	"tisch2": {name: "Tisch mit Geschirr", src: "tnfn_ph_1", x0: -17.1, z0: 18.9, x1: -14.9, z1: 21.1, gy: 0, block: 0.8,
		texs: []string{"tnfn_r_tabl_a", "tnfn_r_komono"}, art: "innen"},
	"schrank": {name: "Schrank", src: "tnfn_ph_1", x0: 14.9, z0: -13.1, x1: 17.1, z1: -11.9, gy: 0, block: 0.8,
		texs: []string{"tnfn_c_clos_b"}, art: "innen"},
	"regal": {name: "Bücherregal", src: "tnfn_ph_1", x0: -15.8, z0: -19.9, x1: -12.9, z1: -18.9, gy: 0, block: 0.8,
		texs: []string{"tnfn_c_book", "tnfn_r_komono"}, art: "innen"},
	"kueche": {name: "Kochstelle", src: "tnfn_ph_1", x0: -23.1, z0: -20.1, x1: -19.8, z1: -18.5, gy: 0, block: 0.8,
		texs: []string{"tnfn_c_kichen", "tnfn_r_komono", "tnfn_komono"}, art: "innen"},
	"kisten": {name: "Kisten", src: "tnfn_ph_1", x0: 18.8, z0: -16.2, x1: 23.1, z1: -12.8, gy: 0, block: 0.8,
		texs: []string{"tnfn_box"}, art: "innen"},
	"wandschirm": {name: "Wandschirm", src: "tnfn_ph_1", x0: -23.1, z0: -17.1, x1: -19.9, z1: -15.9, gy: 0, block: 0.8,
		texs: []string{"tnfn_byoubu_a"}, art: "innen"},
	// more for rooms: the woodcutters' house (wdmn_vlg_ph_1) and Tinker's (tink_room_1f1)
	"kamin": {name: "Kamin", src: "wdmn_vlg_ph_1", x0: -7.4, z0: 10.5, x1: -3.6, z1: 14.4, gy: 0.5, block: 0.8,
		texs: []string{"wood_danro"}, art: "innen"},
	"fell": {name: "Fell-Teppich", src: "wdmn_vlg_ph_1", x0: -6.1, z0: 12.2, x1: 0.1, z1: 17.2, gy: 0.5,
		texs: []string{"kegawa"}, art: "innen"},
	"holztisch": {name: "Holztisch", src: "wdmn_vlg_ph_1", x0: 2.2, z0: 14.8, x1: 4.5, z1: 17.2, gy: 0, block: 0.8,
		texs: []string{"w_tana_table_"}, art: "innen"},
	"bett2": {name: "Bett aus Holz", src: "wdmn_vlg_ph_1", x0: -2.9, z0: -12.9, x1: -0.5, z1: -9.9, gy: 1, block: 0.8,
		texs: []string{"woodman_bed"}, art: "innen"},
	"krug": {name: "Krug", src: "wdmn_vlg_ph_1", x0: -1.6, z0: 16.6, x1: -0.5, z1: 17.8, gy: 1, block: 0.6,
		texs: []string{"tubo"}, art: "innen"},
	"saecke": {name: "Fass und Säcke", src: "wdmn_vlg_ph_1", x0: -5.9, z0: -19.0, x1: -4.1, z1: -17.7, gy: 1, block: 0.8,
		texs: []string{"tarufukuro"}, art: "innen"},
	"axt": {name: "Axt und Besen", src: "wdmn_vlg_ph_1", x0: -1.6, z0: 11.2, x1: 0.2, z1: 12.2, gy: 0.5,
		texs: []string{"ono_houki"}, art: "innen"},
	"ofen": {name: "Ofen", src: "tink_room_1f1", x0: 4.8, z0: -4.2, x1: 7.2, z1: -2.9, gy: -0.5, block: 0.8,
		texs: []string{"kamado"}, art: "innen"},
	"werktisch": {name: "Werktisch", src: "tink_room_1f1", x0: 3.9, z0: -0.1, x1: 6.2, z1: 2.1, gy: -0.5, block: 0.8,
		texs: []string{"table02", "tana_table_etc"}, art: "innen"},
	"kram": {name: "Werkzeug und Kram", src: "tink_room_1f1", x0: 0.6, z0: -4.2, x1: 5.3, z1: -1.4, gy: -0.5, block: 0.8,
		texs: []string{"komono_kb01"}, art: "innen"},
	// caves (goma_cave, kym_cave_1) and ruins (hrpr_ruin_1)
	"tropfstein1": {name: "Tropfstein, groß", src: "goma_cave", x0: -13.4, z0: -14.3, x1: -10.7, z1: -11.9, gy: 7.0, block: 0.6,
		texs: []string{"syounyuuseki"}, turn: true, art: "hoehle"},
	"tropfstein2": {name: "Tropfstein", src: "goma_cave", x0: 2.4, z0: -9.6, x1: 5.1, z1: -7.1, gy: 4.1, block: 0.6,
		texs: []string{"syounyuuseki"}, turn: true, art: "hoehle"},
	"tropfstein3": {name: "Tropfstein, klein", src: "goma_cave", x0: 13.8, z0: -7.4, x1: 16.3, z1: -5.3, gy: 4.7, block: 0.5,
		texs: []string{"syounyuuseki"}, turn: true, art: "hoehle"},
	"pilze": {name: "Leuchtpilze", src: "goma_cave", x0: -9.8, z0: -18.6, x1: -8.1, z1: -16.9, gy: 8.0,
		texs: []string{"kinoko_a"}, turn: true, art: "hoehle"},
	"wurzel": {name: "Baumwurzeln", src: "kym_cave_1", x0: -8.9, z0: -1.3, x1: -4.5, z1: 2.7, gy: 2.0, block: 0.4,
		texs: []string{"kym_nekko01"}, turn: true, art: "hoehle"},
	"holztreppe": {name: "Holztreppe", src: "kym_cave_1", x0: -3.5, z0: -4.5, x1: -0.4, z1: -1.5, gy: 0,
		texs: []string{"wood_kaidan"}, art: "hoehle"},
	"saeule": {name: "Säule", src: "hrpr_ruin_1", x0: 28.5, z0: 23.5, x1: 30.5, z1: 25.5, gy: 0, block: 0.6,
		texs: []string{"hr_pilr"}, turn: true, art: "ruine"},
	"saeule2": {name: "Säule, verziert", src: "hrpr_ruin_1", x0: 23.5, z0: -21.5, x1: 25.5, z1: -19.5, gy: 0, block: 0.6,
		texs: []string{"hrp_pillar02"}, turn: true, art: "ruine"},
	"stumpf": {name: "Säulenstumpf", src: "hrpr_ruin_1", x0: 27.5, z0: -21.5, x1: 29.5, z1: -19.5, gy: 0, block: 0.6,
		texs: []string{"hrp_pillar02"}, turn: true, art: "ruine"},
	"hafen": {name: "Stege mit Booten", src: "urgo_town", x0: -18, z0: -1, x1: 8, z1: 11, gy: 3, ax: -5, az: 5,
		texs: []string{"urgo_sanbasi01", "urgo_s_ship", "urgo_s_ship02", "taru", "taru02", "urgo_tubo"}},
}

type kPlace struct {
	b    string
	x, z float64
	rot  float64
}

func kalay2Places() []kPlace {
	return []kPlace{
		// Hammet's palace gate on the north wall
		{"halle", 0, -23, 0},
		// Gelehrtengasse (west): Kraden, Jenna, Ivan
		{"hausA", -22, -20, 0}, {"hausC", -23, -10, 90}, {"kuppel2", -23, -1, 0},
		{"kuppel1", -11, -21, 45},
		// inn and shops (north-east)
		{"hausE", 11, -20, 0}, {"hausG", 21, -20, 0}, {"hausB", 21, -12, 270},
		// market ring
		{"stand", -6, -12.5, 0}, {"stand", 6, -12.5, 0}, {"stand", -8, -1.5, 90}, {"stand", 8, -1.5, 270},
		// Unterstadt (east, lower)
		{"kuppel3", 19, 4, 0}, {"hausD", 24, 12, 180}, {"hausF", 15, 13, 90},
		// south-west, by the cemetery and the quay
		{"hausF", -12, 7, 0}, {"kuppel1", -23, 15, 0},
		// palms around the market and on the quay
		{"palme", -7, -6, 0}, {"palme", 7, -6, 60}, {"palme", -5, 2, 120}, {"palme", 5, 2, 200},
		{"palme", -15, 12.5, 30}, {"palme", 12, 12.5, 90},
		// refugee tents before the Südtor (outside the wall)
		{"zelt", 28, 25, 0}, {"zelt", 33, 21, 40}, {"zelt", 35, 28, 80},
	}
}

func (kalay2) inner(x, z float64) float64 { return sdRoundBox(x, z, 0, -4, 29, 24, 7) }

func (kalay2) gate(x, z float64) bool {
	for _, g := range [][4]float64{
		{29.5, -6, 2.8, 2.6}, // Nordtor
		{22, 18.5, 3.0, 3.0}, // Südtor
	} {
		if math.Abs(x-g[0]) < g[2] && math.Abs(z-g[1]) < g[3] {
			return true
		}
	}
	return false
}

func (kalay2) basin(x, z float64) bool  { return x > -17.5 && x < 9.5 && z > 13.5 }
func (kalay2) canal(x, z float64) bool  { return math.Abs(x-kPlazaX) < 1.6 && z > -2.5 && z <= 13.5 }
func (kalay2) bridge(x, z float64) bool { return (z > 2.5 && z < 5.5) || (z > 8.5 && z < 11.5) }
func (kalay2) fountR(x, z float64) float64 {
	return math.Hypot(x-kPlazaX, z-kPlazaZ)
}
func (k kalay2) lower(x, z float64) bool { return x > 14 && x < 28.5 && z > 3 && z < 17.5 }

func (k kalay2) height(x, z float64) float64 {
	d := k.inner(x, z)
	switch {
	case k.basin(x, z) || math.Max(z-27, -x-36) > 0:
		return -6.25
	case d >= 0 && d < 1.4 && !k.gate(x, z):
		return 2.5 // wall
	case k.fountR(x, z) < 2.6:
		return 0.5 // water in the basin
	case k.fountR(x, z) < 3.4:
		return 0.75 // basin rim
	case k.canal(x, z) && !k.bridge(x, z):
		return -0.75
	case d < 0 && k.lower(x, z):
		return -1.25 // Unterstadt
	}
	// beach towards the sea outside the wall
	sea := math.Max(z-27, -x-36)
	if d >= 0 && sea > -6 {
		t := sstep(-6, 0, sea)
		return -6.25 * t
	}
	return 0
}

func kalay2Spec(r *ROM) terrSpec {
	k := kalay2{}
	const (
		tSand = iota
		tGround
		tPave
		tWall
		tWallTop
		tSea
		tBank
		tWater
		tQuay
	)
	attr := uint32(0)
	if c, err := r.LoadCol("hrpr_town_1a"); err == nil {
		cnt := map[uint32]int{}
		for _, t := range c.Tris {
			if t.N.Y > 0.9 {
				cnt[t.Attr]++
			}
		}
		for a, v := range cnt {
			if v > cnt[attr] {
				attr = a
			}
		}
	}
	road := func(x, z float64) bool {
		return math.Hypot(x-kPlazaX, z-kPlazaZ) < 9 ||
			distSeg(x, z, 31, -6, 8, -6) < 1.6 || // Nordtor -> market
			distSeg(x, z, 6, 0, 22, 19) < 1.6 || // market -> Südtor
			distSeg(x, z, 0, -14, 0, -20) < 1.6 || // market -> palace
			distSeg(x, z, -16, -24, -16, 11) < 1.3 || // Gelehrtengasse
			(z > 11 && z < 13.5 && x > -18 && x < 10) // quay promenade
	}
	return terrSpec{
		X0: -kalayExt(), Z0: -kalayExt(), X1: kalayExt(), Z1: kalayExt(), Step: 1,
		H:      k.height,
		Warp:   k.warp,
		Jitter: 0,
		Attr:   attr,
		Light:  Vec{-0.45, 0.9, 0.55},
		Texs: []terrTex{
			{"hrpr_town_1a", 5122}, // sand
			{"hrpr_town_1a", 255},  // town ground
			{"hrpr_town_1a", 4361}, // paving
			{"hrpr_town_1a", 5735}, // wall face
			{"hrpr_town_1a", 4361}, // wall top (paving)
			{"urgo_town", 114},     // sea
			{"hrpr_town_1a", 6126}, // bank
			{"urgo_town", 114},     // water (fountain, canal)
			{"urgo_town", 2481},    // quay wall
		},
		Tex: func(c, n Vec) int {
			x, z := c.X, c.Z
			switch {
			case c.Y < -5.5:
				return tSea
			case n.Y > 0.7 && ((k.fountR(x, z) < 2.65 && c.Y > 0.3 && c.Y < 0.6) || (k.canal(x, z) && c.Y < -0.5)):
				return tWater
			case n.Y < 0.7 && (k.basin(x+1, z) || k.basin(x, z+1) || k.basin(x-1, z) || c.Y < -1.5):
				return tQuay
			case n.Y < 0.7 && k.inner(x, z) < 2:
				return tWall
			case n.Y < 0.7:
				return tBank
			case c.Y > 2.2:
				return tWallTop
			case k.fountR(x, z) < 3.5 && c.Y > 0.6:
				return tPave
			case k.inner(x, z) < 0 && road(x, z):
				return tPave
			case k.inner(x, z) < 0 || k.gate(x, z):
				return tGround
			}
			return tSand
		},
		Walk: func(c, n Vec) bool {
			if k.canal(c.X, c.Z) && c.Y < -0.3 {
				return false
			}
			if k.fountR(c.X, c.Z) < 3.5 && c.Y > 0.3 {
				return false
			}
			return n.Y > 0.8 && c.Y > -1.5 && c.Y < 2
		},
		Tint: func(p Vec, sh float64) [3]float64 {
			if p.Y < -5 {
				return [3]float64{sh * 0.42, sh * 0.5, sh * 0.85}
			}
			if (k.fountR(p.X, p.Z) < 2.65 && p.Y > 0.3 && p.Y < 0.6) || (k.canal(p.X, p.Z) && p.Y < -0.5) {
				return [3]float64{sh * 0.55, sh * 0.95, sh * 1.0}
			}
			return [3]float64{sh, sh, sh}
		},
	}
}

// kalay2Props turns the places into prop specs (buildings without floor).
func kalay2Props() []propSpec {
	var ps []propSpec
	for _, p := range kalay2Places() {
		b := kB[p.b]
		cx, cz := (b.x0+b.x1)/2, (b.z0+b.z1)/2
		y := 0.0
		if p.b == "zelt" || p.b == "palme" {
			y = 0
		}
		if (kalay2{}).lower(p.x, p.z) && (kalay2{}).inner(p.x, p.z) < 0 {
			y = -1.25
		}
		ps = append(ps, propSpec{
			Src: b.src, Sel: pieceSel{b.x0, b.z0, b.x1, b.z1},
			Anchor: Vec{cx, b.gy, cz}, At: Vec{p.x, y, p.z}, RotDeg: turnDeg(b, p.rot),
			MinY: b.gy - 0.4, UseMin: true, Skip: kGroundTex,
		})
	}
	// harbour: piers, boats, barrels and jars of Port Ragol (decoration)
	ps = append(ps, propSpec{
		Src: "urgo_town", Sel: pieceSel{-18, -1, 8, 11},
		Texs:   []string{"urgo_sanbasi01", "urgo_s_ship", "urgo_s_ship02", "taru", "taru02", "urgo_tubo"},
		Anchor: Vec{-5, 3, 5}, At: Vec{-4, 0, 20.5},
	})
	return ps
}

// warp makes the fountain round and the canal and basin walls vertical:
// the vertex on the low side of a step moves up to the step's edge.
func (k kalay2) warp(x, z float64, p Vec) Vec {
	r := k.fountR(x, z)
	radial := func(to float64) Vec {
		f := to / r
		return Vec{kPlazaX + (x-kPlazaX)*f, p.Y, kPlazaZ + (z-kPlazaZ)*f}
	}
	switch {
	case r >= 3.4 && r < 4.4:
		return radial(3.45)
	case r >= 2.6 && r < 3.0:
		return radial(2.62)
	case r >= 3.0 && r < 3.4:
		return radial(3.4)
	case r >= 1.6 && r < 2.6:
		return radial(2.57)
	}
	if z > -2.5 && z <= 13.5 && !k.bridge(x, z) && math.Abs(math.Abs(x-kPlazaX)-2) < 0.01 {
		p.X = kPlazaX + math.Copysign(1.65, x-kPlazaX)
		return p
	}
	if k.canal(x, z) && !k.bridge(x, z) {
		switch {
		case z > 1.5 && z < 2.5:
			p.Z = 2.45
		case z > 5.5 && z < 6.5:
			p.Z = 5.55
		case z > 7.5 && z < 8.5:
			p.Z = 8.45
		case z > 11.5 && z < 12.5:
			p.Z = 11.55
		}
	}
	return p
}

// turnDeg: the turn a catalogue piece gets (cut-out buildings keep facing south).
func turnDeg(b kBuild, deg float64) float64 {
	if !b.turn {
		return 0
	}
	return deg
}
