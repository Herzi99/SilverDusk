// Party members walking behind Matthew in field areas.
//
// Built with tools/follow/build.sh into follow_blob.go; appended to every
// area overlay and called once per frame from the overlay's frame function
// (vtable slot 3) with a pointer to its context. No globals, no libraries:
// every game address comes in through the context.

typedef unsigned int u32;
typedef int s32;
typedef unsigned short u16;
typedef short s16;
typedef unsigned char u8;

#define TRAIL 64      // trail points (power of two)
#define STEP 0x600    // distance between trail points (fx32, 0.375)
#define GAP 5         // trail points between two walkers
#define MAXF 3        // followers

struct row {          // people row (24 bytes)
	u32 chr;          // character | flag << 16
	u32 move;
	s32 x, y, z;
	u32 dir;
};

struct ctx {
	// filled in by the build
	u32 player;       // () -> Matthew's actor
	u32 lookup;       // (slot or character) -> actor or 0
	u32 spawn;        // (field, rows, 0): put the people of a table into the area
	u32 fieldptr;     // address of the field object pointer
	u32 party;        // address of the party order (bytes, 0xff ends)
	u32 posoff;       // actor: position (fx32 x, y, z)
	u32 drawoff;      // actor: drawn position
	u32 faceoff;      // actor: facing (u16)
	u32 setanim;      // (actor + 0x164, index, 1, 1): play the actor's animation number index
	u32 flagget;      // (flag) -> set?
	u32 flag;         // only while this story flag is set (0: always)
	u32 mode;         // bit 0: the party follows, bit 1: the first of the party leads
	u32 leadflag;     // the leader rule only while this flag is set (after the end)
	char walk[8];     // animation names
	char wait[8];
	// state (zero when the overlay is loaded)
	u32 state;        // 0 new, 1 running, 2 nothing to do
	u32 n;
	u32 act[MAXF];
	u32 moving[MAXF];
	u32 slot[MAXF];   // their townspeople slot (8..31)
	u32 head;
	s32 tx[TRAIL], ty[TRAIL], tz[TRAIL];
	struct row rows[MAXF + 1];
};

typedef u32 (*fn0)(void);
typedef u32 (*fn1)(u32);
typedef u32 (*fn3)(u32, u32, u32);

static s32 iabs(s32 v) { return v < 0 ? -v : v; }

static u16 facing(s32 dx, s32 dz) {
	// 0 south (+z), 0x4000 east (+x), 0x8000 north, 0xc000 west
	s32 ax = iabs(dx), az = iabs(dz);
	if (ax > 2 * az) return dx > 0 ? 0x4000 : 0xc000;
	if (az > 2 * ax) return dz > 0 ? 0x0000 : 0x8000;
	if (dx > 0) return dz > 0 ? 0x2000 : 0x6000;
	return dz > 0 ? 0xe000 : 0xa000;
}

typedef u32 (*fn4)(u32, u32, u32, u32);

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

void follow_frame(struct ctx *c) {
	u8 *party = (u8 *)c->party;
	s16 *leader = (s16 *)(c->party - 2); // the saved field character (save+0x2bec)
	if ((c->mode & 2) && ((fn1)c->flagget)(c->leadflag)) {
		// the first of the party walks the field from the next area on
		if (party[0] < 8 && *leader != party[0]) *leader = party[0];
	}
	if (!(c->mode & 1) || c->state == 2) return;
	if (c->flag && !((fn1)c->flagget)(c->flag)) return;
	u32 pl = ((fn0)c->player)(); // the character walking the field
	if (!pl) return;
	s32 *pp = (s32 *)(pl + c->posoff);
	if (c->state == 0) {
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
		// party members land in the party slots 0..7; the game takes the
		// leader's slot for "the player", so they move to free slots of
		// townspeople (8..31)
		u32 *slot0 = *(u32 **)(c->lookup + 0x78);
		u32 *slot8 = *(u32 **)(c->lookup + 0x7c);
		u32 got = 0;
		for (u32 i = 0; i < n; i++) {
			u32 ch = c->rows[i].chr;
			u32 a = slot0[ch];
			if (!a) continue;
			u32 k = 8;
			while (k < 32 && slot8[k]) k++;
			if (k >= 32) continue;
			slot8[k] = a;
			slot0[ch] = 0;
			c->slot[got] = k;
			c->act[got++] = a;
		}
		if (!got) return;
		c->n = got;
		for (u32 i = 0; i < TRAIL; i++) {
			c->tx[i] = pp[0]; c->ty[i] = pp[1]; c->tz[i] = pp[2];
		}
		c->state = 1;
	}
	// the game may rebuild its actors (after a battle, a scene): start again
	u32 *slot8 = *(u32 **)(c->lookup + 0x7c);
	for (u32 i = 0; i < c->n; i++) {
		if (slot8[c->slot[i]] != c->act[i]) {
			c->state = 0;
			c->n = 0;
			c->head = 0;
			for (u32 j = 0; j < MAXF; j++) c->moving[j] = 0;
			return;
		}
	}
	u32 h = c->head;
	s32 dx = pp[0] - c->tx[h], dz = pp[2] - c->tz[h];
	if (iabs(dx) + iabs(dz) >= STEP || iabs(pp[1] - c->ty[h]) > 0x3000) {
		h = (h + 1) & (TRAIL - 1);
		c->head = h;
		c->tx[h] = pp[0]; c->ty[h] = pp[1]; c->tz[h] = pp[2];
	}
	for (u32 i = 0; i < c->n; i++) {
		u32 a = c->act[i];
		u32 k = (h - (i + 1) * GAP) & (TRAIL - 1);
		s32 *ap = (s32 *)(a + c->posoff);
		s32 *dp = (s32 *)(a + c->drawoff);
		s32 mx = c->tx[k] - ap[0], mz = c->tz[k] - ap[2];
		u32 mv = (mx | mz) != 0;
		if (mv) *(u16 *)(a + c->faceoff) = facing(mx, mz);
		ap[0] = dp[0] = c->tx[k];
		ap[1] = dp[1] = c->ty[k];
		ap[2] = dp[2] = c->tz[k];
		if (mv && c->moving[i] == 0) anim(c, a, c->walk);
		if (mv) c->moving[i] = 8;
		else if (c->moving[i] && --c->moving[i] == 0) anim(c, a, c->wait);
	}
}
