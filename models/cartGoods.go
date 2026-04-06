package models

type Cart struct {
	Id           int
	Title        string
	Price        float64
	GoodsVersion string
	Uid          int
	Num          int
	GoodsGift    string
	GoodsFitting string
	GoodsColor   string
	GoodsImg     string
	GoodsAttr    string
	Checked      bool
}

func (Cart) TableName() string {
	return "cart"
}

func HasCurrGoods(cartList []Cart, currentGoods Cart) int {
	for i := range cartList {
		if cartList[i].Id == currentGoods.Id && cartList[i].GoodsColor == currentGoods.GoodsColor {
			return i
		}
	}
	return -1
}
