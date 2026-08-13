package model

type GuardCollection struct {
	Id            int    `orm:"id,omitempty"            json:"id"`  //
	CollName      string `orm:"collName"      json:"collName"`      //
	CommName      string `orm:"commName"      json:"commName"`      //
	PollPeriod    int    `orm:"pollPeriod"    json:"pollPeriod"`    //
	OfflinePeriod int    `orm:"offlinePeriod" json:"offlinePeriod"` //
	Status        int    `orm:"status"        json:"status"`        //
}
