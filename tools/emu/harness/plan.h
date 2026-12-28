// Shared plan driver for the emulator harnesses (same plan language as run.py).
// The emulator provides: frame(), key(bit, down), r8/r16/r32(addr), shot(path).
#pragma once
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <string>
#include <vector>
#include <sstream>
#include <chrono>
#include <functional>

struct Emu {
  std::function<void()> frame;
  std::function<void(int, bool)> key;  // bit: 0 A 1 B 2 Sel 3 Start 4 R 5 L 6 U 7 D 8 R 9 L 10 X 11 Y
  std::function<uint32_t(uint32_t)> r32;
  std::function<uint32_t(uint32_t)> r7;  // ARM7 bus (sound registers)
  std::function<uint16_t(uint32_t)> r16;
  std::function<void(uint32_t, uint16_t)> w16;
  std::function<void(const std::string&)> shot;  // write 256x384 PPM
};

static int keyBit(const std::string& k) {
  static const char* names[] = {"a", "b", "select", "start", "right", "left", "up", "down", "r", "l", "x", "y"};
  for (int i = 0; i < 12; i++) if (k == names[i]) return i;
  fprintf(stderr, "unknown key %s\n", k.c_str()); exit(2);
}

static void runPlan(Emu& e, const std::string& plan, const std::string& outdir, bool eu) {
  const uint32_t chars = eu ? 0x021ED664 : 0x021ED4C4;
  const uint32_t regions = eu ? 0x02078B94 : 0x02078AD4, heap = eu ? 0x02079278 : 0x020791B8,
                 cur = eu ? 0x207de04 : 0x207dd44;
  long n = 0; int shotn = 0;
  int warpA = -1, warpE = 0; long warpUntil = 0;
  std::vector<unsigned> holdFlags;
  auto setFlag = [&](unsigned f) { uint32_t a = (eu ? 0x0207B204 : 0x0207B144) + 0xB08 + (f / 16) * 2; e.w16(a, e.r16(a) | (1 << (f % 16))); };
  auto t0 = std::chrono::steady_clock::now();
  auto step = [&](long frames, int key, bool mash) {
    for (long i = 0; i < frames; i++) {
      if (key >= 0) e.key(key, mash ? (i % 8 < 4) : true);
      e.frame(); n++;
      if (warpA >= 0) {
        if (n <= warpUntil) { e.w16(cur, warpA); e.w16(cur + 2, warpE); for (unsigned f : holdFlags) setFlag(f); }
        else { printf("warp held until %ld now %u %u\n", warpUntil, e.r16(cur), e.r16(cur + 2)); warpA = -1; }
      }
    }
    if (key >= 0) e.key(key, false);
  };
  auto report = [&](const std::string& tag) {
    std::string tex;
    for (int k = 0; k < 5; k++) {
      uint32_t b = regions + 0x18 * k, lo = e.r32(b), hi = e.r32(b + 4), op = e.r32(b + 8);
      char buf[64]; snprintf(buf, sizeof buf, " r%d:%s:%d", k, op ? "open" : "shut", hi >= lo ? (int)(hi - lo) : -1);
      tex += buf;
    }
    uint32_t hp = e.r32(heap); long freeB = 0, big = 0, nb = 0;
    if (hp >= 0x02000000 && hp < 0x02400000) {
      uint32_t blk = e.r32(hp + 0x24); int guard = 0;
      while (blk >= 0x02000000 && blk < 0x02400000 && guard++ < 10000) {
        uint32_t sz = e.r32(blk + 4); freeB += sz; if ((long)sz > big) big = sz; nb++; blk = e.r32(blk + 0xC);
      }
    }
    int snd = 0;
    for (int c = 0; c < 16; c++) if (e.r7(0x04000400 + 16 * c) & 0x80000000u) snd++;
    printf("MEM %s frame %ld area %u ent %u sound %d heapfree %ld largest %ld blocks %ld tex%s\n", tag.c_str(), n,
           e.r16(cur), e.r16(cur + 2), snd, freeB, big, nb, tex.c_str());
    fflush(stdout);
  };
  std::stringstream ss(plan); std::string s;
  while (std::getline(ss, s, ',')) {
    if (s.empty()) continue;
    if (s == "s" || s.rfind("s=", 0) == 0) {
      shotn++; char nm[32]; snprintf(nm, sizeof nm, "%03d", shotn);
      e.shot(outdir + "/" + (s.size() > 2 ? s.substr(2) : std::string(nm)) + ".ppm"); continue;
    }
    if (s == "m" || s.rfind("m=", 0) == 0) { report(s.size() > 2 ? s.substr(2) : ""); continue; }
    if (s.rfind("setpos:", 0) == 0) { float x, z; sscanf(s.c_str(), "setpos:%f:%f", &x, &z); uint32_t p = e.r32(chars);
      int32_t fx = (int32_t)(x * 4096), fz = (int32_t)(z * 4096);
      for (int o : {0x5c, 0x68, 0xd4, 0x104}) { e.w16(p + o, fx & 0xFFFF); e.w16(p + o + 2, (uint32_t)fx >> 16); }
      for (int o : {0x64, 0x70, 0xdc, 0x10c}) { e.w16(p + o, fz & 0xFFFF); e.w16(p + o + 2, (uint32_t)fz >> 16); }
      continue; }
    if (s == "pos") { uint32_t p = e.r32(chars); printf("POS %.2f %.2f %.2f\n", (int32_t)e.r32(p + 0x5c) / 4096.0, (int32_t)e.r32(p + 0x60) / 4096.0, (int32_t)e.r32(p + 0x64) / 4096.0); continue; }
    if (s.rfind("findz:", 0) == 0) { float z; sscanf(s.c_str(), "findz:%f", &z); int32_t fz = (int32_t)(z * 4096);
      for (uint32_t a = 0x02000000; a < 0x02400000; a += 4) if ((int32_t)e.r32(a) == fz) {
        int32_t x = e.r32(a - 8), y = e.r32(a - 4); if (x > -40 * 4096 && x < 40 * 4096 && y > -20 * 4096 && y < 20 * 4096) printf("FIND %08x x %.2f y %.2f z %.2f\n", a - 8, x / 4096.0, y / 4096.0, z); }
      continue; }
    if (s == "actors") { for (int k = 0; k < 24; k++) { uint32_t p = e.r32(chars + 4 * k); if (p < 0x02000000 || p >= 0x02400000) continue;
        printf("ACTOR %d %08x x %.2f z %.2f\n", k, p, (int32_t)e.r32(p + 0x5c) / 4096.0, (int32_t)e.r32(p + 0x64) / 4096.0); } continue; }
    if (s.rfind("getflag:", 0) == 0) { unsigned f; sscanf(s.c_str(), "getflag:%x", &f); uint32_t a = (eu ? 0x0207B204 : 0x0207B144) + 0xB08 + (f / 16) * 2;
      printf("GETFLAG %x %d\n", f, (e.r16(a) >> (f % 16)) & 1); continue; }
    if (s.rfind("wflag:", 0) == 0) { unsigned f; sscanf(s.c_str(), "wflag:%x", &f); holdFlags.push_back(f); continue; }
    if (s.rfind("clrflag:", 0) == 0) { unsigned f; sscanf(s.c_str(), "clrflag:%x", &f); uint32_t a = (eu ? 0x0207B204 : 0x0207B144) + 0xB08 + (f / 16) * 2;
      e.w16(a, e.r16(a) & ~(1 << (f % 16))); printf("FLAG %x cleared\n", f); continue; }
    // ship mode of the party (save+0x2c42): 4 on the ship
    if (s.rfind("shipmode:", 0) == 0) { unsigned v; sscanf(s.c_str(), "shipmode:%u", &v); e.w16((eu ? 0x0207B204 : 0x0207B144) + 0x2C42, v); continue; }
    if (s.rfind("flag:", 0) == 0) { unsigned f; sscanf(s.c_str(), "flag:%x", &f); uint32_t a = (eu ? 0x0207B204 : 0x0207B144) + 0xB08 + (f / 16) * 2;
      e.w16(a, e.r16(a) | (1 << (f % 16))); printf("FLAG %x set\n", f); continue; }
    if (s == "npcs") { uint32_t a0 = e.r32(chars), vt = e.r32(a0);
      for (uint32_t a = 0x02000000; a < 0x02400000; a += 4) if (e.r32(a) == vt)
        printf("NPC %08x x %.2f y %.2f z %.2f\n", a, (int32_t)e.r32(a + 0x5c) / 4096.0, (int32_t)e.r32(a + 0x60) / 4096.0, (int32_t)e.r32(a + 0x64) / 4096.0);
      continue; }
    if (s == "dump") { uint32_t p = e.r32(chars); printf("DUMP"); for (int o = 0; o < 0x400; o += 4) printf(" %x:%08x", o, e.r32(p + o)); printf("\n"); continue; }
    if (s == "dbgpos") { uint32_t p = e.r32(chars); printf("actor0 %08x pos? %08x\n", p, e.r32(0x021e68cc)); for (int o = 0; o < 0x200; o += 4) if (p + o == 0x021e68cc) printf("offset %x\n", o); continue; }
    if (s.rfind("rd:", 0) == 0) { unsigned a, n; sscanf(s.c_str(), "rd:%x:%x", &a, &n); printf("RD %08x", a); for (unsigned i = 0; i < n; i += 4) printf(" %08x", e.r32(a + i)); printf("\n"); continue; }
    if (s.rfind("warp:", 0) == 0) { sscanf(s.c_str(), "warp:%d:%d:%ld", &warpA, &warpE, &warpUntil); continue; }
    if (s.rfind("poke:", 0) == 0) { unsigned a, v; sscanf(s.c_str(), "poke:%x:%i", &a, &v); e.w16(a, v); continue; }
    auto c = s.find(':'); std::string k = s.substr(0, c); long f = atol(s.substr(c + 1).c_str());
    if (k == "w") step(f, -1, false);
    else if (k[0] == 'h') step(f, keyBit(k.substr(1)), false);
    else step(f, keyBit(k), true);
  }
  double secs = std::chrono::duration<double>(std::chrono::steady_clock::now() - t0).count();
  printf("frames %ld in %.1fs, %d shots\n", n, secs, shotn);
}

static void writePPM(const std::string& path, const uint32_t* px, int w, int h, bool bgr) {
  FILE* f = fopen(path.c_str(), "wb"); if (!f) return;
  fprintf(f, "P6\n%d %d\n255\n", w, h);
  for (int i = 0; i < w * h; i++) {
    uint32_t p = px[i]; uint8_t r = p, g = p >> 8, b = p >> 16;
    if (bgr) { r = p >> 16; b = p; }
    fputc(r, f); fputc(g, f); fputc(b, f);
  }
  fclose(f);
}
