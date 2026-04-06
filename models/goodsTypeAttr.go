package models

type GoodsTypeAttr struct {
	Id        int       `json:"id"`
	CateId    int       `json:"cate_id"`
	Title     string    `json:"title"`
	AttrType  string    `json:"attr_type"`
	AttrValue string    `json:"attr_value"`
	Status    int       `json:"status"`
	Sort      int       `json:"sort"`
	AddTime   int       `json:"add_time"`
	GoodsType GoodsType `gorm:"foreignKey:CateId; refrence:Id"`
}

func (GoodsTypeAttr) TableName() string {
	return "goods_type_attribute"
}
