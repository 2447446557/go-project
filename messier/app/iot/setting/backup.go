package setting

import "messier/app/iot/guard/utils"

func BackupFiles() (bool, string) {
	utils.DirIsExist("./tmp")
	dirMap := []string{"./plugin", "./selfpara"}

	zipFileName := "./tmp/backup_" + SystemState.SN + ".zip"

	_ = utils.CompressDirsToZip(dirMap, zipFileName)

	return true, zipFileName
}
