module pidAgent

go 1.15

replace github.com/einride/pid-go => go.einride.tech/pid v0.1.0 // indirect

require (
	github.com/astaxie/beego v1.12.3
	github.com/einride/pid-go v0.1.0 // indirect
	github.com/felixge/pidctrl v0.0.0-20160307080219-7b13bcae7243
	github.com/go-redis/redis v6.15.9+incompatible
	github.com/goburrow/modbus v0.1.0
	github.com/goburrow/serial v0.1.0
	github.com/gogf/gf v1.16.6
	github.com/onsi/ginkgo v1.16.5 // indirect
	github.com/onsi/gomega v1.18.1 // indirect
)
