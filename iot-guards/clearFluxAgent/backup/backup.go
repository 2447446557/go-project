package backup

import (
	"clearFluxAgent/flux"
	"fmt"
	"github.com/gogf/gf/os/glog"
	"strings"
)

// 表格级的数据备份

// backupElectTable 电表的备份
func backupElectTable(sourceDBName, destinationDBName string, tableName string, ct int) {
	// 1 将线上的数据同步到线下
	// 2
	sql := "SELECT " + strings.Join(strings.Split("ep eq f ia ib ic p pa pb pc pf pfa pfb pfc qa qb qc qm st ua uab ub ubc uc uca", " "), ",")
	sql += fmt.Sprintf(`,ep*%v as value INTO "%v"."autogen"."%v" FROM "%v"."autogen"."%v"`, ct, destinationDBName, tableName, sourceDBName, tableName)
	glog.Debug(sql)
	flux.QueryExec(flux.New(), sql)
}

// backupWaterTable 水表的备份

// 分体空调设备表的备份
