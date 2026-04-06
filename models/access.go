package models

type Access struct {
	Id          int
	ModuleName  string
	Type        int // 1.表示模块 2.表示菜单 3.表示操作
	ActionName  string
	Url         string
	ModuleId    int // module_id = 0表示模块
	Sort        int
	Description string
	AddTime     int
	Status      int
	AccessItem  []Access `gorm:"foreignKey:ModuleId;refrences:Id"`
	Checked     bool     `gorm:"-"` // 注释表示数据库忽略本字段
}

func (Access) TableName() string {
	return "access"
}
