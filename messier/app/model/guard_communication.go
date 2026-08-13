package model

type GuardCommunication struct {
	Id     int    `orm:"id,omitempty"    json:"id,omitempty"` //
	Name   string `orm:"name"  json:"name"`                   //
	Type   string `orm:"type"  json:"type"`                   //
	Param  []byte `orm:"param" json:"param"`                  //
	Status int    `orm:"status" json:"status"`                //
}

type GuardCommunicationMap struct {
	Id     int                    `orm:"id,omitempty"    json:"id,omitempty"` //
	Name   string                 `orm:"name"  json:"name"`                   //
	Type   string                 `orm:"type"  json:"type"`                   //
	Param  map[string]interface{} `orm:"param" json:"param"`                  //
	Status int                    `orm:"status" json:"status"`
}
