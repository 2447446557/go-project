package tools

import "time"

type Linear struct {
	k, b float64
}

func NewLinearGen(t1, t2 time.Time, v1, v2 float64) *Linear {
	k := (v1 - v2) / float64(t1.UnixNano()-t2.UnixNano())
	b := v1 - float64(t1.UnixNano()/1000)*k
	return &Linear{
		k: k,
		b: b,
	}
}

func (l *Linear) CalcY(x time.Time) float64 {
	return float64(x.UnixNano()/1000)*l.k + l.b
}
