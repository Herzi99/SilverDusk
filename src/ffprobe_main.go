//go:build sdtools

package main

func ffROM(path, out string) {
	r, _ := LoadROM(path)
	g, _ := LoadGame(r, 1)
	g.SetFastText(true)
	g.SetSkipIntro(true)
	g.Save(out)
}
