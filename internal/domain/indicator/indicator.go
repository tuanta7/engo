// Package indicator computes technical indicators one OHLC at a time, so a
// value can never depend on data that came later.
package indicator

import "github.com/tuanta7/engo/internal/domain"

type Indicator interface {
	// Update adds the next closed OHLC and returns one value per output, in the
	// order of Spec.Outputs, or nil while there is not enough data yet.
	Update(o domain.OHLC) []float64
}

// window holds the last values, up to its size.
type window struct {
	values []float64
	size   int
}

func newWindow(size int) *window {
	return &window{size: size}
}

func (w *window) push(v float64) {
	if len(w.values) == w.size {
		copy(w.values, w.values[1:])
		w.values = w.values[:w.size-1]
	}
	w.values = append(w.values, v)
}

func (w *window) full() bool { return len(w.values) == w.size }

func (w *window) mean() float64 {
	sum := 0.0
	for _, v := range w.values {
		sum += v
	}
	return sum / float64(len(w.values))
}

// smoothed is a moving average that starts as the mean of its first values and
// then moves towards each new value by weight.
type smoothed struct {
	seed   *window
	weight float64
	value  float64
	ready  bool
}

func newExponential(period int) *smoothed {
	return &smoothed{seed: newWindow(period), weight: 2 / float64(period+1)}
}

// newWilder is the slower smoothing Wilder defined for RSI and ATR.
func newWilder(period int) *smoothed {
	return &smoothed{seed: newWindow(period), weight: 1 / float64(period)}
}

func (s *smoothed) update(v float64) (float64, bool) {
	if s.ready {
		s.value += s.weight * (v - s.value)
		return s.value, true
	}
	s.seed.push(v)
	if s.seed.full() {
		s.value, s.ready = s.seed.mean(), true
	}
	return s.value, s.ready
}
