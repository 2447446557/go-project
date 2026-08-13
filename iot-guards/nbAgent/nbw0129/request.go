package nbw0129

// 服务器 -> 表计
// 各类请求指令

// GetMeterData [4.1]读表计数据
func GetMeterData(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbw0129Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x01, 0x1F90)

	//03求数据域校验码，合成数据字节数组
	buf := []byte{
		0x00, 0x00, 0x00, //14-16:NC
	}
	jyw := f.DoJYW(buf)
	data := append(buf, jyw...) //17-18:JYW
	//04设置数据域
	f.SetData(data)

	return f.Bytes(), nil
}

//[4.2]设置表计底数
//HOLD

//[4.3]多次卡充值
//HOLD

//[4.4]设置囤积量和报警量
//TODO

//[4.5]读表计地址
//HOLD

//[4.6]写阀门控制(开阀控制)
// 开阀门控制操作模式（mode）
// 55H	开阀后剩余量到 0 自动关阀。
// AAH	开阀后剩余量到 0 不关阀
//TODO
func OpenMeterValve(channel string, mode uint8) ([]byte, error) {
	return nil, nil
}

// CloseMeterValve [4.7]写阀门控制(关阀控制)
func CloseMeterValve(channel string) ([]byte, error) {
	//初始化帧结构体
	f := &Nbw0129Frame{}

	//01设置地址
	err := f.SetAddress(channel)
	if err != nil {
		return nil, err
	}

	//02设置指令及数据标识
	f.SetFuncAndDataFlag(0x2A, 0x17A0)

	//03求数据域校验码，合成数据字节数组
	buf := []byte{
		0x99,       //14:关阀门控制操作
		0x00, 0x00, //15-16:NC
	}
	jyw := f.DoJYW(buf)
	data := append(buf, jyw...) //17-18:JYW
	//04设置数据域
	f.SetData(data)

	return f.Bytes(), nil
}

//[4.8]用户充值指令
//TODO

//[4.9]表具恢复出厂设置
//HOLD

//[4.10]修改目标服务器 IP 地址
//TODO

//[4.11]修改上报周期和超时限制
//TODO

//[4.12]备用地址主动上传协议
//表计 -> 服务器，handler.go内
//HOLD
