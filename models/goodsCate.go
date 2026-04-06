package models

type GoodsCate struct {
	Id             int
	Title          string
	CateImg        string
	Link           string
	Pid            int    // 分类类别
	Template       string // 空表示加载默认模板
	SubTitle       string
	Keywords       string
	Description    string
	Sort           int
	AddTime        int
	Status         int
	GoodsCateItems []GoodsCate `gorm:"foreignKey:pid;refrence:id"`
}

func (GoodsCate) TableName() string {
	return "goods_cate"
}
