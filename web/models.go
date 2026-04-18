package web

// Content 代表一个全局唯一的内容，仅由 ID 标识。
// Content 集合不再预设，而是从所有 Stage 的 Items 中聚合去重派生。
type Content struct {
	ID string
}

// Item 代表某个 Content 在某个 Stage 中的一次出现：
// - Order 决定该环节内的顺序
// - Info 为该 (Stage, Content) 组合独有的扩展信息（任意键值对）
type Item struct {
	ContentID string
	Order     int
	Info      map[string]interface{}
}

// Stage 代表一个环节，包含若干 Item。Stage 本身可配置、可扩展。
type Stage struct {
	ID    string
	Name  string
	Order int
	Items []Item
}
