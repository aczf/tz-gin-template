package common

// IDUriForm 用于绑定路径参数中的正整数主键（如 /items/:id）。
type IDUriForm struct {
	ID int `uri:"id" binding:"min=1"`
}

// PagerForm 用于绑定分页查询参数，页码从 1 开始，单页条数限制在 1~20。
type PagerForm struct {
	Page  int `form:"page" binding:"min=1"`
	Limit int `form:"limit" binding:"min=1,max=20"`
}
