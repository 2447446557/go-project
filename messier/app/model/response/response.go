package response

type KVInterface struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

type KVSort []KVInterface

func (p KVSort) Len() int {
	return len(p)
}
func (p KVSort) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]

}
func (p KVSort) Less(i, j int) bool {
	if p[i].Key <= p[j].Key {
		return true
	}
	return false
}
