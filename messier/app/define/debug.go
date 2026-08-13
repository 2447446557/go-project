package define

type ControlReq struct {
	ChannelId string `json:"channelId"`
	Addr      string `json:"addr"`
	Cmd       string `json:"cmd"`
	CmdParam  string `json:"cmdParam"`
}
