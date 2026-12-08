//go:build sdtools

package main

// Developer tools on the command line (go build -tags sdtools): probes and
// test renders for working out the game's formats. Not in the released app.

import (
	"os"
	"strconv"
)

func runDevTool() bool {
	if len(os.Args) > 3 && os.Args[1] == "--quickstart" {
		quickStart(os.Args[2], os.Args[3])
		return true
	}
	if len(os.Args) > 2 && os.Args[1] == "--region" {
		regionProbe(os.Args[2])
		return true
	}
	if len(os.Args) > 2 && os.Args[1] == "--selftest" {
		selftest(os.Args[2])
		return true
	}
	if len(os.Args) > 3 && os.Args[1] == "--render" {
		rendertest(os.Args[2], os.Args[3:])
		return true
	}
	if len(os.Args) > 4 && os.Args[1] == "--rend2" {
		rend2(os.Args[2], os.Args[3], os.Args[4])
		return true
	}
	if len(os.Args) > 3 && os.Args[1] == "--ffrom" {
		ffROM(os.Args[2], os.Args[3])
		return true
	}
	if len(os.Args) > 3 && os.Args[1] == "--a9" {
		a9Probe(os.Args[2], os.Args[3])
		return true
	}
	if len(os.Args) > 2 && os.Args[1] == "--nodes" {
		nodesProbe(os.Args[2])
		return true
	}
	if len(os.Args) > 2 && os.Args[1] == "--snd2" {
		snd2Probe(os.Args[2])
		return true
	}
	if len(os.Args) > 2 && os.Args[1] == "--wm" {
		if len(os.Args) == 6 {
			tx, _ := strconv.Atoi(os.Args[3])
			tz, _ := strconv.Atoi(os.Args[4])
			wmTop(os.Args[2], tx, tz, os.Args[5])
		} else if len(os.Args) > 9 {
			tx, _ := strconv.Atoi(os.Args[3])
			tz, _ := strconv.Atoi(os.Args[4])
			d, _ := strconv.ParseFloat(os.Args[6], 64)
			pd, _ := strconv.ParseFloat(os.Args[7], 64)
			ox, _ := strconv.ParseFloat(os.Args[8], 64)
			oz, _ := strconv.ParseFloat(os.Args[9], 64)
			wmPreview(os.Args[2], tx, tz, os.Args[5], d, pd, ox, oz)
		} else {
			wmBest(os.Args[2])
		}
		return true
	}
	if len(os.Args) > 2 && os.Args[1] == "--textcheck" {
		textCheck(os.Args[2])
		return true
	}
	if len(os.Args) > 4 && os.Args[1] == "--bootprobe" {
		bootProbe(os.Args[2], os.Args[3], os.Args[4])
		return true
	}
	if len(os.Args) > 2 && os.Args[1] == "--kinds" {
		kindNames(os.Args[2])
		return true
	}
	if len(os.Args) > 3 && os.Args[1] == "--maptest" {
		mapTest(os.Args[2], os.Args[3])
		return true
	}
	if len(os.Args) > 2 && os.Args[1] == "--probe-inst" {
		probeInst(os.Args[2])
		return true
	}
	return false
}
