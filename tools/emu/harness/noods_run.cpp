// NooDS harness: noods_run ROM PLAN OUTDIR  (the save is ROM with .sav)
#include "plan.h"
#define private public
#define protected public
#include "core.h"
#include "settings.h"

int main(int argc, char** argv) {
  if (argc < 4) { fprintf(stderr, "usage\n"); return 2; }
  Settings::directBoot = 1; Settings::fpsLimiter = 0; Settings::threaded2D = 0; Settings::threaded3D = 0;
  Settings::emulateAudio = 1; Settings::savesFolder = 0; Settings::screenFilter = 0; Settings::highRes3D = 0; if (getenv("ARM7HLE")) Settings::arm7Hle = 1; if (getenv("ROMRAM")) Settings::romInRam = 1;
  Core* core;
  try { core = new Core(argv[1]); } catch (int err) { fprintf(stderr, "core error %d\n", err); return 1; }
  std::string rom = argv[1]; bool eu = rom.find("_eu") != std::string::npos || getenv("EU");
  { FILE* f = fopen(argv[1], "rb"); char c[4]; fseek(f, 0xC, SEEK_SET); fread(c, 1, 4, f); fclose(f); eu = c[3] == 'P'; }
  static uint32_t fb[256 * 384];
  Emu e;
  e.frame = [&] { int f0 = core->fpsCount; do { core->running.store(true); core->runCore(); } while (core->fpsCount == f0); uint32_t tmp[256 * 384]; core->gpu.getFrame(tmp, false) ? (void)memcpy(fb, tmp, sizeof fb) : (void)0; };
  e.key = [&](int k, bool d) { d ? core->input.pressKey(k) : core->input.releaseKey(k); };
  e.r32 = [&](uint32_t a) { return core->memory.read<uint32_t>(false, a); };
  e.r7 = [&](uint32_t a) { return core->memory.read<uint32_t>(true, a); };
  e.r16 = [&](uint32_t a) { return core->memory.read<uint16_t>(false, a); };
  e.w16 = [&](uint32_t a, uint16_t v) { core->memory.write<uint16_t>(false, a, v); };
  e.shot = [&](const std::string& p) { writePPM(p, fb, 256, 384, false); };
  if (getenv("PCDBG")) for (int i = 0; i < 10; i++) { for (int k = 0; k < 50; k++) e.frame();
    printf("pc9 %08x halted9 %d pc7 %08x halted7 %d\n", *core->interpreter[0].registers[15], core->interpreter[0].halted, *core->interpreter[1].registers[15], core->interpreter[1].halted); }
  runPlan(e, argv[2], argv[3], eu);
  core->cartridgeNds.writeSave();
  return 0;
}
