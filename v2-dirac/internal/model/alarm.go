package model

import "github.com/gogf/gf/v2/os/gtime"

type InfluxAlertReq struct {
	Id            string      `json:"id"`
	Message       string      `json:"message"`
	Time          *gtime.Time `json:"time"`
	Duration      int         `json:"duration"`
	Level         string      `json:"level"`
	Data          *Data       `json:"data"`
	PreviousLevel string      `json:"previousLevel"`
}

type Data struct {
	Series []*Series `json:"series"`
}

type Series struct {
	Name    string            `json:"name"`
	Tags    map[string]string `json:"tags"`
	Columns string            `json:"columns"`
	Values  [][]interface{}   `json:"values"`
}

type InfluxAlertRes struct {
}
