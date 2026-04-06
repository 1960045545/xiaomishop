package models

type Goods struct {
	Id            int       // 商品id
	Title         string    // 商品名
	SubTitle      string    // 商品子标题
	GoodsSn       string    //
	CateId        int       // 商品类型id 外键
	ClickCount    int       // 商品点击数
	GoodsNumber   int       // 库存
	Price         float64   // 线上价格
	MarketPrice   float64   // 线下价格
	RelationGoods string    // 关联商品 格式：1,5,6,2
	GoodsAttr     string    // 商品更多属性
	GoodsColor    string    // 商品颜色
	GoodsVersion  string    // 商品版本
	GoodsImg      string    // 商品图片
	GoodsGift     string    // 赠品
	GoodsFitting  string    // 配件
	GoodsKeywords string    // 商品关键词
	GoodsDesc     string    // 描述
	GoodsContent  string    // 商品详情
	IsDelete      int       // 是否删除
	IsHot         int       // 是否热销
	IsBest        int       // 是否是最好的
	IsNew         int       // 是否是新品
	GoodsTypeId   int       // 商品类型id 外键
	Sort          int       // 排序
	Status        int       // 商品状态
	AddTime       int       // 增加时间
	GoodsCate     GoodsCate `gorm:"foreignKey:CateId; refrence:Id"`
	GoodsType     GoodsType `gorm:"foreignKey:GoodsTypeId; refrence:Id"`
}

func (Goods) TableName() string {
	return "goods"
}

// 根据分类获取推荐商品
// 使用111表示热门 精品 新品 每一位使用1表示选中 0表示不需要
// 必需使用三位数字来进行选择
func GetGoodsByCategory(cateId int, goodsType string, limitNum int) []Goods {
	// 判断cateId是否为顶级分类 顶级分类需要获得二级分类与顶级分类的所有数据
	// 二级分类与顶级分类都需要id
	tempSlice, _, _ := GetAllCateId(cateId)

	goodsList := []Goods{}
	where := "cate_id in ?"
	nameList := []string{"is_hot", "is_best", "is_new"}
	for i := range 3 {
		if goodsType[i]-'0' == 1 {
			where = where + " AND " + nameList[i] + "=1"
		}
	}
	DB.Where(where, tempSlice).Limit(limitNum).Order("sort DESC").Find(&goodsList)
	return goodsList
}
