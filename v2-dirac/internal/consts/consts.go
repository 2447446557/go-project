package consts

var AlarmInfluxLevel = map[string]int{"CRITICAL": 1, "WARNING": 2, "INFO": 3, "OK": 4}

// 网关未响应超时时间，单位分钟
const UnresponsiveTime = "@every 3m"
