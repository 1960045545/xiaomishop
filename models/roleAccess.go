package models

type RoleAccess struct {
	Id       int
	RoleId   int
	AccessId int
}

func (RoleAccess) TableName() string {
	return "role_access"
}
