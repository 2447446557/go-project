package control

type Param struct {
	Command string
	Value   string
}

type Control struct {
	GateWayFlag string
	Version     string
	Step        int
	UserId      uint
	System      string
	ChannelId   string
	Param       []*Param
	RecordId    string
}
