package define

type Valid struct {
	IsValid bool `json:"isValid"` // 是否有效
}

type IdVersion struct {
	Id      uint   `json:"id"`
	Version string `json:"version"`
}

type PluginInstallType struct {
	Install bool `json:"install"`
}

type OnlineVersion struct {
	Version string `json:"version"`
}

type Image struct {
	Image string `json:"image"`
}
