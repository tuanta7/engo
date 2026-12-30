package indicator

import "github.com/tuanta7/engo/internal/domain"

type sma struct{ closes *window }

func (i *sma) Update(o domain.OHLC) []float64 {
	i.closes.push(o.Close)
	if !i.closes.full() {
		return nil
	}
	return []float64{i.closes.mean()}
}

type ema struct{ average *smoothed }

func (i *ema) Update(o domain.OHLC) []float64 {
	if value, ready := i.average.update(o.Close); ready {
		return []float64{value}
	}
	return nil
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

type rsi struct {
	gains, losses *smoothed
	previousClose float64
	started       bool
}

func (i *rsi) Update(o domain.OHLC) []float64 {
	change := o.Close - i.previousClose
	i.previousClose = o.Close
	if !i.started {
		i.started = true
		return nil
	}

	gain, ready := i.gains.update(max(change, 0))
	loss, _ := i.losses.update(max(-change, 0))
	switch {
	case !ready:
		return nil
	case gain == 0 && loss == 0:
		return []float64{50}
	default:
		return []float64{100 * gain / (gain + loss)}
	}
}
