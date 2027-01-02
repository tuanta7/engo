package indicator

import "github.com/tuanta7/engo/internal/domain"

var macdSpec = Spec{
	Type:        "macd",
	Label:       "MACD",
	Description: "Fast EMA minus slow EMA, with a signal line",
	Params: []Param{
		periodParam("fast", 12),
		periodParam("slow", 26),
		periodParam("signal", 9),
	},
	Outputs: []string{"line", "signal", "histogram"},
	build: func(p map[string]float64) Indicator {
		return &macd{
			newExponential(int(p["fast"])),
			newExponential(int(p["slow"])),
			newExponential(int(p["signal"])),
		}
	},
}

type macd struct{ fast, slow, signal *smoothed }

func (i *macd) Update(o domain.OHLC) []float64 {
	fast, fastReady := i.fast.update(o.Close)
	slow, slowReady := i.slow.update(o.Close)
	if !fastReady || !slowReady {
		return nil
	}
	line := fast - slow
	signal, ready := i.signal.update(line)
	if !ready {
		return nil
	}
	return []float64{line, signal, line - signal}
}
