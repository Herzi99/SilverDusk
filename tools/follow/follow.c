// Party members walking behind the field character, and choosing the field
// character by the party order of the game's menu.
//
// Built with tools/follow/build.sh into follow_blob.go; appended to every
// area overlay. follow_frame runs once per frame from the overlay's frame
// function (vtable slot 3), follow_entrances from its entrance getter
// (slot 5). No globals, no libraries: every game address comes in through
// the context.

typedef unsigned int u32;
typedef int s32;
typedef unsigned short u16;
typedef short s16;
typedef unsigned char u8;

#define TRAIL 64      // trail points (power of two)
#define STEP 0x600    // distance between trail points (fx32, 0.375)
#define GAP 5         // trail points between two walkers
#define MAXF 3        // followers
#define HERE 0x1f0    // entrance number of "where the character was"

struct row {          // people row (24 bytes)
	u32 chr;          // character | flag << 16
	u32 move;
	s32 x, y, z;
	u32 dir;
};

// kept in story flags 0x1d80-0x1df7 (word aligned; saved, survive the area
// reload; the padding byte is the door byte of tueren.go, never written here)
struct here {
	s32 x, y, z;
	u16 dir;
	u8 set;           // 1: the next load of entrance HERE puts the character here
};

struct ctx {
	// filled in by the build
	u32 player;       // () -> the field character's actor
	u32 lookup;       // (slot or character) -> actor or 0
	u32 spawn;        // (field, rows, 0): put the people of a table into the area
	u32 fieldptr;     // address of the field object pointer
	u32 party;        // address of the party order (bytes, 0xff ends)
	u32 posoff;       // actor: position (fx32 x, y, z)
	u32 drawoff;      // actor: drawn position
	u32 faceoff;      // actor: facing (u16)
	u32 setanim;      // (actor + 0x164, index, 1, 1): play the actor's animation number index
	u32 flagget;      // (flag) -> set?
	u32 flag;         // the party follows only while this flag is set (0: always)
	u32 mode;         // bit 0: the party follows, bit 1: the first of the party leads,
	                  // bit 2: world map (the leader changes only in areas: the game's
	                  // player is the leader's slot, changing it here hands control to a companion)
	u32 leadflag;     // the leader rule only while this flag is set (0: always)
	u32 here;         // address of struct here
	u32 texload;      // (actor + 0x164) -> loads the model's textures into VRAM
	char walk[8];     // animation names
	char wait[8];
	// state (zero when the overlay is loaded)
	u32 state;        // 0 new, 1 running, 2 nothing to do
	u32 n;
	u32 act[MAXF];
	u32 chr[MAXF];
	u32 moving[MAXF];
	u32 body[MAXF];   // world map: 1 when the textures could be loaded
	u32 head;
	s32 tx[TRAIL], ty[TRAIL], tz[TRAIL];
	struct row rows[MAXF + 1];
	u32 ent[16];      // entrance table "here" (two rows of 32 bytes)
};

typedef u32 (*fn0)(void);
typedef u32 (*fn1)(u32);
typedef u32 (*fn3)(u32, u32, u32);
typedef u32 (*fn4)(u32, u32, u32, u32);

static s32 iabs(s32 v) { return v < 0 ? -v : v; }

static u16 facing(s32 dx, s32 dz) {
	// 0 south (+z), 0x4000 east (+x), 0x8000 north, 0xc000 west
	s32 ax = iabs(dx), az = iabs(dz);
	if (ax > 2 * az) return dx > 0 ? 0x4000 : 0xc000;
	if (az > 2 * ax) return dz > 0 ? 0x0000 : 0x8000;
	if (dx > 0) return dz > 0 ? 0x2000 : 0x6000;
	return dz > 0 ? 0xe000 : 0xa000;
}

// animations by name: actor+0x1e8 list (12-byte entries, first word points
// at u16 length, +4 name), +0x1f8 count (as the player's own update does)
static void anim(struct ctx *c, u32 a, char *name) {
	u32 len = 0;
	while (name[len]) len++;
	u32 list = *(u32 *)(a + 0x1e8);
	s32 cnt = *(s32 *)(a + 0x1f8);
	if (!list) return;
	for (s32 i = 0; i < cnt && i < 128; i++) {
		u32 e = *(u32 *)(list + 12 * i);
		if (!e || *(u16 *)e != len) continue;
		char *nm = *(char **)(e + 4);
		u32 k = 0;
		while (k < len && nm[k] == name[k]) k++;
		if (k == len) {
			((fn4)c->setanim)(a + 0x164, i, 1, 1);
			return;
		}
	}
}

static u32 flagok(struct ctx *c, u32 f) { return !f || ((fn1)c->flagget)(f); }

// the current area and entrance (u16, u16) lie 0x12 bytes behind the party order
static u16 *current(struct ctx *c) { return (u16 *)(c->party + 0x12); }

// Entrance getter: while "here" is set, the area is entered at the place
// the character stood (entrance HERE, with the camera of an entrance of the
// table: the first one).
u32 follow_entrances(struct ctx *c, u32 table) {
	struct here *h = (struct here *)c->here;
	if (!(c->mode & 2) || !h->set || !table || current(c)[1] != HERE) return table;
	u32 cam = ((u32 *)table)[5];
	u32 *e = c->ent;
	e[0] = HERE; e[1] = h->x; e[2] = h->y; e[3] = h->z;
	e[4] = h->dir; e[5] = cam; e[6] = 0; e[7] = 0;
	e[8] = 0xffff;
	for (u32 i = 9; i < 16; i++) e[i] = 0;
	return (u32)e;
}

void follow_frame(struct ctx *c) {
	u8 *party = (u8 *)c->party;
	s16 *leader = (s16 *)(c->party - 2); // the saved field character (save+0x2bec)
	struct here *h = (struct here *)c->here;
	if (h->set && current(c)[1] == HERE && c->state == 0) h->set = 0; // arrived
	u32 pl = ((fn0)c->player)();
	if (!pl) return;
	s32 *pp = (s32 *)(pl + c->posoff);
	if ((c->mode & 6) == 2 && flagok(c, c->leadflag) && party[0] < 8 && *leader != party[0]) {
		// the first of the party walks the field: reload the area where the
		// character stands
		*leader = party[0];
		h->x = pp[0]; h->y = pp[1]; h->z = pp[2];
		h->dir = *(u16 *)(pl + c->faceoff);
		h->set = 1;
		u32 field = *(u32 *)c->fieldptr;
		*(u16 *)(field + 0x12dc) = current(c)[0];
		*(u16 *)(field + 0x12de) = HERE;
		c->state = 2;
		return;
	}
	if (!(c->mode & 1) || c->state == 2) return;
	if (!flagok(c, c->flag)) return;
	// world map on the ship (save+0x2c42 == 4): the party is aboard
	u32 ship = (c->mode & 4) && *(u16 *)(c->party + 0x54) == 4;
	if (c->state == 0) {
		if (ship) return;
		c->state = 2;
		u32 n = 0;
		for (u32 i = 0; i < 4 && party[i] != 0xff && n < MAXF; i++) {
			if (party[i] > 7 || (s32)party[i] == *leader) continue;
			if (((fn1)c->lookup)(party[i])) continue; // already here (a scene)
			struct row *r = &c->rows[n++];
			r->chr = party[i];
			r->move = 0;
			r->x = pp[0]; r->y = pp[1]; r->z = pp[2];
			r->dir = 0;
		}
		if (!n) return;
		c->rows[n].chr = 0xffff;
		((fn3)c->spawn)(*(u32 *)c->fieldptr, (u32)c->rows, 0);
		// party members land in their party slots (scenes then find them)
		u32 got = 0;
		for (u32 i = 0; i < n; i++) {
			u32 a = ((fn1)c->lookup)(c->rows[i].chr);
			if (!a) continue;
			c->chr[got] = c->rows[i].chr;
			c->act[got++] = a;
		}
		if (!got) return;
		c->n = got;
		if (c->mode & 4) {
			// world map: people come without textures and without body
			// (byte +0x220); the game does both only for the leader
			// (no room for the textures: no body rather than a white one)
			for (u32 i = 0; i < got; i++) {
				c->body[i] = ((fn1)c->texload)(c->act[i] + 0x164) != 0;
				*(u8 *)(c->act[i] + 0x220) = c->body[i];
			}
		}
		// the trail starts behind the character (companions spawned on top of
		// it would hold it in place on the world map)
		u16 f = *(u16 *)(pl + c->faceoff);
		s32 bx = 0, bz = 0;
		if (f < 0x2000 || f >= 0xe000) bz = -STEP;       // facing south: behind is north
		else if (f < 0x6000) bx = -STEP;                 // east
		else if (f < 0xa000) bz = STEP;                  // north
		else bx = STEP;                                  // west
		for (u32 i = 0; i < TRAIL; i++) {
			u32 k = (TRAIL - i) & (TRAIL - 1);           // i points behind head 0
			c->tx[k] = pp[0] + bx * (s32)i; c->ty[k] = pp[1]; c->tz[k] = pp[2] + bz * (s32)i;
		}
		for (u32 i = 0; i < c->n; i++) {
			u32 k = (TRAIL - (i + 1) * GAP) & (TRAIL - 1);
			s32 *ap = (s32 *)(c->act[i] + c->posoff);
			s32 *dp = (s32 *)(c->act[i] + c->drawoff);
			ap[0] = dp[0] = c->tx[k]; ap[1] = dp[1] = c->ty[k]; ap[2] = dp[2] = c->tz[k];
		}
		c->state = 1;
	}
	// the game may rebuild its actors (after a battle, a scene): start again
	for (u32 i = 0; i < c->n; i++) {
		if (((fn1)c->lookup)(c->chr[i]) != c->act[i]) {
			c->state = 0;
			c->n = 0;
			c->head = 0;
			for (u32 j = 0; j < MAXF; j++) c->moving[j] = 0;
			return;
		}
	}
	u32 hd = c->head;
	s32 dx = pp[0] - c->tx[hd], dz = pp[2] - c->tz[hd];
	if (iabs(dx) + iabs(dz) >= STEP || iabs(pp[1] - c->ty[hd]) > 0x3000) {
		hd = (hd + 1) & (TRAIL - 1);
		c->head = hd;
		c->tx[hd] = pp[0]; c->ty[hd] = pp[1]; c->tz[hd] = pp[2];
	}
	for (u32 i = 0; i < c->n; i++) {
		u32 a = c->act[i];
		u32 k = (hd - (i + 1) * GAP) & (TRAIL - 1);
		s32 *ap = (s32 *)(a + c->posoff);
		s32 *dp = (s32 *)(a + c->drawoff);
		if (ship) { // aboard: no body, under the ship
			*(u8 *)(a + 0x220) = 0;
			ap[0] = dp[0] = pp[0]; ap[1] = dp[1] = pp[1]; ap[2] = dp[2] = pp[2];
			c->tx[k] = pp[0]; c->ty[k] = pp[1]; c->tz[k] = pp[2];
			continue;
		}
		if (c->mode & 4) *(u8 *)(a + 0x220) = c->body[i];
		s32 mx = c->tx[k] - ap[0], mz = c->tz[k] - ap[2];
		u32 mv = (mx | mz) != 0;
		if (mv) *(u16 *)(a + c->faceoff) = facing(mx, mz);
		ap[0] = dp[0] = c->tx[k];
		ap[1] = dp[1] = c->ty[k];
		ap[2] = dp[2] = c->tz[k];
		if (c->mode & 4) {
			// world map: companions come with scale 0 (only the leader is
			// drawn there); take the leader's
			*(u32 *)(a + 0x110) = *(u32 *)(pl + 0x110);
			*(u32 *)(a + 0x114) = *(u32 *)(pl + 0x114);
		}
		if (mv && c->moving[i] == 0) anim(c, a, c->walk);
		if (mv) c->moving[i] = 8;
		else if (c->moving[i] && --c->moving[i] == 0) anim(c, a, c->wait);
	}
}
