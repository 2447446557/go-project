package tools

import (
	"sort"
	"time"
)

type Step struct {
	src map[int64]int //源数据，时间戳作为key、状态值作为value
}

type TimestampData []int64

func (p TimestampData) Len() int {
	return len(p)
}
func (p TimestampData) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]

}
func (p TimestampData) Less(i, j int) bool {
	return p[i] < p[j]
}

// 创建新阶跃序列
func NewStep() *Step {
	return &Step{
		src: make(map[int64]int),
	}
}

func (s *Step) AddKeyPoint(t time.Time, v int) {
	s.src[t.Unix()] = v
}

func (s *Step) GenY(t time.Time) int {
	var last int64
	for _, v := range s.Keys() {
		if t.Unix() >= last && t.Unix() < v {
			return s.src[last]
		}
		last = v
	}
	return 0
}

func (s *Step) Keys() (keys TimestampData) {
	for k, _ := range s.src {
		keys = append(keys, k)
	}
	sort.Sort(keys)
	return

}

func (s *Step) Data() (times []time.Time, value []int) {

	for _, key := range s.Keys() {
		times = append(times, time.Unix(key, 0))
		value = append(value, s.src[key])
	}
	return
}
