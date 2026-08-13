// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// DataLost is the golang structure for table data_lost.
type DataLost struct {
	Id      int    `json:"id"      orm:"id"      ` //
	Topic   string `json:"topic"   orm:"topic"   ` //
	Message string `json:"message" orm:"message" ` //
	Status  uint   `json:"status"  orm:"status"  ` // 0未操作，1已操作
}
