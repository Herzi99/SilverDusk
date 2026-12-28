package main

// Command line of the file packages (export.go, docs/EXPORT.md):
//
//	silverdusk export <base.nds> <built.nds> <out.sdexport | folder/>
//	silverdusk apply-export [--force] [--with-mark] <rom.nds> <package> [<out.nds>]

import (
	"fmt"
	"os"
	"strings"
)

// runExportTool runs the export commands; false when the command line is
// none of them.
func runExportTool(args []string) bool {
	if len(args) < 2 {
		return false
	}
	switch args[1] {
	case "export":
		os.Exit(exportCmd(args[2:]))
	case "apply-export":
		os.Exit(applyExportCmd(args[2:]))
	}
	return false
}

func exportCmd(args []string) int {
	if len(args) != 3 {
		fmt.Println("usage: silverdusk export <base.nds> <built.nds> <out.sdexport | folder/>")
		return 2
	}
	base, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Println(err)
		return 1
	}
	built, err := os.ReadFile(args[1])
	if err != nil {
		fmt.Println(err)
		return 1
	}
	x, err := MakeExport(base, built)
	if err != nil {
		fmt.Println("export:", err)
		return 1
	}
	out := args[2]
	if strings.HasSuffix(out, "/") || strings.HasSuffix(out, string(os.PathSeparator)) {
		err = x.WriteDir(out)
	} else {
		var b []byte
		if b, err = x.ZipBytes(); err == nil {
			err = writeFileAtomic(out, b)
		}
	}
	if err != nil {
		fmt.Println("export:", err)
		return 1
	}
	m := x.Manifest
	add := 0
	for _, f := range m.Files {
		if f.Action == "add" {
			add++
		}
	}
	fmt.Printf("%s: %d files replaced, %d added, arm9 %v, %d overlay table rows, %d directories\n",
		out, len(m.Files)-add, add, m.Arm9 != nil, len(m.Overlays), len(m.FileSystem.Directories))
	return 0
}

func applyExportCmd(args []string) int {
	var opt ApplyOptions
	var pos []string
	for _, a := range args {
		switch a {
		case "--force":
			opt.Force = true
		case "--with-mark":
			opt.WithMark = true
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) < 2 || len(pos) > 3 {
		fmt.Println("usage: silverdusk apply-export [--force] [--with-mark] <rom.nds> <package.sdexport | folder> [<out.nds>]")
		return 2
	}
	out := strings.TrimSuffix(pos[0], ".nds") + "_mod.nds"
	if len(pos) == 3 {
		out = pos[2]
	}
	rom, err := os.ReadFile(pos[0])
	if err != nil {
		fmt.Println(err)
		return 1
	}
	x, err := ReadExport(pos[1])
	if err != nil {
		fmt.Println(err)
		return 1
	}
	res, rep, err := ApplyExport(rom, x, opt)
	for _, n := range rep.Notes {
		fmt.Println("note:", n)
	}
	for _, n := range rep.Mismatches {
		fmt.Println("changed by someone else:", n)
	}
	if err != nil {
		fmt.Println("apply-export:", err)
		return 1
	}
	if err := writeFileAtomic(out, res); err != nil {
		fmt.Println(err)
		return 1
	}
	fmt.Printf("written: %s (%d MB)\n", out, len(res)>>20)
	if rep.Identical {
		fmt.Println("the result is byte for byte Silver Dusk's own build")
	}
	if len(rep.Conflicts) > 0 {
		fmt.Printf("files of the game this package changes (%d, see conflicts.json):\n", len(rep.Conflicts))
		for _, c := range rep.Conflicts {
			fmt.Printf("  %s: %s\n", c.Path, c.Note)
		}
	}
	return 0
}
