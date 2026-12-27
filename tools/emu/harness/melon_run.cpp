// melonDS harness: melon_run ROM SAV PLAN OUTDIR  (SAV "-": none; the save is written to OUTDIR/save.sav)
#include "plan.h"
#include "NDS.h"
#include "NDSCart.h"
#include "GPU_Soft.h"
#include "Args.h"
#include "Platform.h"
#include <memory>
namespace melonDS::Platform { extern std::string g_savePath; }
using namespace melonDS;

static std::unique_ptr<u8[]> readAll(const char* p, u32& len) {
  FILE* f = fopen(p, "rb"); if (!f) { len = 0; return nullptr; }
  fseek(f, 0, SEEK_END); len = ftell(f); fseek(f, 0, SEEK_SET);
  auto b = std::make_unique<u8[]>(len); fread(b.get(), 1, len, f); fclose(f); return b;
}

int main(int argc, char** argv) {
  if (argc < 5) { fprintf(stderr, "usage\n"); return 2; }
  u32 romlen, savlen = 0;
  auto rom = readAll(argv[1], romlen);
  bool eu = rom[0xF] == 'P';
  NDSArgs args;
  if (getenv("NOJIT")) args.JIT = std::nullopt;
  auto* nds = new NDS(std::move(args));
  nds->SetRenderer(std::make_unique<SoftRenderer>(*nds));
  NDSCart::NDSCartArgs ca;
  if (std::string(argv[2]) != "-") { ca.SRAM = readAll(argv[2], savlen); ca.SRAMLength = savlen; }
  Platform::g_savePath = std::string(argv[4]) + "/save.sav";
  auto cart = NDSCart::ParseROM(std::move(rom), romlen, nullptr, std::move(ca));
  if (!cart) { fprintf(stderr, "cart failed\n"); return 1; }
  nds->Reset();
  nds->SetNDSCart(std::move(cart));
  nds->SetupDirectBoot("game.nds");
  nds->Start();
  u32 mask = 0xFFF;
  static uint32_t fb[256 * 384];
  Emu e;
  e.frame = [&] { nds->SetKeyMask(mask); nds->RunFrame(); };
  e.key = [&](int k, bool d) { if (d) mask &= ~(1u << k); else mask |= 1u << k; };
  e.r32 = [&](uint32_t a) { return nds->ARM9Read32(a); };
  e.r7 = [&](uint32_t a) { return nds->ARM7Read32(a); };
  e.r16 = [&](uint32_t a) { return (uint16_t)nds->ARM9Read16(a); };
  e.w16 = [&](uint32_t a, uint16_t v) { nds->ARM9Write16(a, v); };
  e.shot = [&](const std::string& p) {
    void *top, *bot; nds->GPU.GetFramebuffers(&top, &bot);
    memcpy(fb, top, 256 * 192 * 4); memcpy(fb + 256 * 192, bot, 256 * 192 * 4);
    writePPM(p, fb, 256, 384, true);
  };
  runPlan(e, argv[3], argv[4], eu);
  // let the save be written out (melonDS writes it a little after the game's last write)
  for (int i = 0; i < 120; i++) nds->RunFrame();
  delete nds;
  return 0;
}
