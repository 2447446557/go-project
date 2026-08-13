package mysqlx

// Info 数据落盘失败留存记录（topic, message 两列，与 data_lost 表对应）。
type Info struct {
	Topic   string
	Message string
}
