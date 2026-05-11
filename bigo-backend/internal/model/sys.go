package model

// SysRole 对应 sys_role 表
type SysRole struct {
	BaseEntity
	ID       int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleCode string `gorm:"column:role_code;type:varchar(64);not null;uniqueIndex" json:"roleCode"`
	RoleName string `gorm:"column:role_name;type:varchar(64);not null" json:"roleName"`
	RoleDesc string `gorm:"column:role_desc;type:varchar(255)" json:"roleDesc"`
	Enabled  bool   `gorm:"column:enabled;not null;default:true" json:"enabled"`
}

func (SysRole) TableName() string {
	return "sys_role"
}

// SysPermission 对应 sys_permission 表
type SysPermission struct {
	BaseEntity
	ID             int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	PermissionCode string `gorm:"column:permission_code;type:varchar(64);not null;uniqueIndex" json:"permissionCode"`
	PermissionName string `gorm:"column:permission_name;type:varchar(64);not null" json:"permissionName"`
	PermissionDesc string `gorm:"column:permission_desc;type:varchar(255)" json:"permissionDesc"`
}

func (SysPermission) TableName() string {
	return "sys_permission"
}

// SysUserRole 对应 sys_user_role 表
type SysUserRole struct {
	BaseEntity
	ID     int64 `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID int64 `gorm:"column:user_id;not null;index" json:"userId"`
	RoleID int64 `gorm:"column:role_id;not null;index" json:"roleId"`
}

func (SysUserRole) TableName() string {
	return "sys_user_role"
}

// SysRolePermission 对应 sys_role_permission 表
type SysRolePermission struct {
	BaseEntity
	ID           int64 `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleID       int64 `gorm:"column:role_id;not null;index" json:"roleId"`
	PermissionID int64 `gorm:"column:permission_id;not null;index" json:"permissionId"`
}

func (SysRolePermission) TableName() string {
	return "sys_role_permission"
}
