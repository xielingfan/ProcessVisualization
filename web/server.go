package web

import (
	"html/template"

	"github.com/gin-gonic/gin"
)

func NewServer(store *Store) *gin.Engine {
	r := gin.Default()
	r.SetFuncMap(template.FuncMap{
		"sortedKeys": sortedKeys,
		"coreKeys":   store.CoreKeys,
		"restKeys":   store.RestKeys,
	})
	r.LoadHTMLGlob("web/templates/*.html")

	h := &Handler{Store: store}
	r.GET("/", h.Index)
	r.GET("/search", h.Search)
	r.GET("/users/:uid", h.UserDetail)
	r.GET("/users/:uid/records/:rid", h.RecordDetail)
	r.GET("/users/:uid/records/:rid/stages/:sid", h.StageDetail)
	r.GET("/users/:uid/records/:rid/contents/:cid", h.ContentAcross)
	return r
}
