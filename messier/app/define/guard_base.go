package define

type GuardBaseDevice struct {
	Online  int     `json:"online"`
	Offline int     `json:"offline"`
	Percent float64 `json:"percent"`
}

type GuardBaseComm struct {
	Percent float64 `json:"percent"`
}
