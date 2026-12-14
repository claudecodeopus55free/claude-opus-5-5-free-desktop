package budget

type SessionCost struct {
	StandardInputMTok float64
	CachedInputMTok   float64
	OutputMTok        float64
	TotalUSD          float64
}

func EstimateOpus55(stdIn, cachedIn, out float64) SessionCost {
	total := stdIn*4.0 + cachedIn*0.20 + out*20.0
	return SessionCost{
		StandardInputMTok: stdIn,
		CachedInputMTok:   cachedIn,
		OutputMTok:        out,
		TotalUSD:          total,
	}
}
