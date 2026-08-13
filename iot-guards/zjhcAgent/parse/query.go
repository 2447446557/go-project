package parse

type Query struct {
	Type string
	Flag []byte
}

var Q []Query

func InitTimingDataAcquisition() {
	Q = []Query{
		{
			Type: "u",
			Flag: []byte{0x33, 0x32, 0x34, 0x35},
		}, {
			Type: "i",
			Flag: []byte{0x33, 0x32, 0x35, 0x35},
		},
		{
			Type: "p",
			Flag: []byte{0x33, 0x32, 0x36, 0x35},
		}, {
			Type: "pf",
			Flag: []byte{0x33, 0x32, 0x39, 0x35},
		}, {
			Type: "ep",
			Flag: []byte{0x33, 0x33, 0x33, 0x33},
		},
	}
}
