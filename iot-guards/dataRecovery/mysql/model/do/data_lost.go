// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// DataLost is the golang structure of table data_lost for DAO operations like Where/Data.
type DataLost struct {
	g.Meta  `orm:"table:data_lost, do:true"`
	Id      interface{} //
	Topic   interface{} //
	Message interface{} //
	Status  interface{} // 0未操作，1已操作
}
