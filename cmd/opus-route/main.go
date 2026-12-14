package main

import (
	"flag"
	"fmt"
	"opusroute/internal/budget"
)

func main() {
	cached := flag.Float64("cached-mtok", 2.5, "cached input MTok")
	out := flag.Float64("output-mtok", 0.2, "output MTok")
	flag.Parse()

	res := budget.EstimateOpus55(0.25, *cached, *out)
	fmt.Printf("Opus 5.5 Estimate | std=0.25 cached=%.2f out=%.2f | total=$%.2f\n",
		res.CachedInputMTok, res.OutputMTok, res.TotalUSD)
}
