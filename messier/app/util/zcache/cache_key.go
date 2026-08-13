package zcache

const (
	// CachePrefix 缓存前缀
	CachePrefix = "cacheOv2_"

	// SysAuthMenu 缓存菜单KEY
	SysAuthMenu = CachePrefix + "sysAuthMenu"
	// SysDict 字典缓存菜单KEY
	SysDict = CachePrefix + "sysDict"
	// SysRole 角色缓存key
	SysRole = CachePrefix + "sysRole"

	// SysAuthTag 权限缓存TAG标签
	SysAuthTag = CachePrefix + "sysAuthTag"
	// SysDictTag 字典缓存标签
	SysDictTag = CachePrefix + "sysDictTag"
)
