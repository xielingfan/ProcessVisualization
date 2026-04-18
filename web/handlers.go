package web

import (
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Store *Store
}

func (h *Handler) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{})
}

// Search 按用户 ID 搜索：命中则跳转到该用户的记录列表；未命中回到首页并提示。
func (h *Handler) Search(c *gin.Context) {
	uid := strings.TrimSpace(c.Query("uid"))
	if uid == "" {
		c.Redirect(http.StatusFound, "/")
		return
	}
	if _, ok := h.Store.GetUser(uid); !ok {
		c.HTML(http.StatusOK, "index.html", gin.H{"NotFound": uid})
		return
	}
	c.Redirect(http.StatusFound, "/users/"+uid)
}

func (h *Handler) UserDetail(c *gin.Context) {
	u, ok := h.Store.GetUser(c.Param("uid"))
	if !ok {
		c.String(http.StatusNotFound, "user not found")
		return
	}
	c.HTML(http.StatusOK, "user.html", gin.H{
		"User":    u,
		"Records": u.SortedRecords(),
	})
}

func (h *Handler) RecordDetail(c *gin.Context) {
	u, r, ok := h.Store.FindRecord(c.Param("uid"), c.Param("rid"))
	if !ok {
		c.String(http.StatusNotFound, "record not found")
		return
	}
	c.HTML(http.StatusOK, "record.html", gin.H{
		"User":     u,
		"Record":   r,
		"Stages":   r.SortedStages(),
		"Contents": r.DerivedContents(),
	})
}

func (h *Handler) StageDetail(c *gin.Context) {
	u, r, ok := h.Store.FindRecord(c.Param("uid"), c.Param("rid"))
	if !ok {
		c.String(http.StatusNotFound, "record not found")
		return
	}
	st, items, ok := r.StageItems(c.Param("sid"))
	if !ok {
		c.String(http.StatusNotFound, "stage not found")
		return
	}
	c.HTML(http.StatusOK, "stage.html", gin.H{
		"User":   u,
		"Record": r,
		"Stage":  st,
		"Items":  items,
	})
}

func (h *Handler) ContentAcross(c *gin.Context) {
	u, r, ok := h.Store.FindRecord(c.Param("uid"), c.Param("rid"))
	if !ok {
		c.String(http.StatusNotFound, "record not found")
		return
	}
	cid := c.Param("cid")
	if !r.HasContent(cid) {
		c.String(http.StatusNotFound, "content not found")
		return
	}
	c.HTML(http.StatusOK, "content.html", gin.H{
		"User":        u,
		"Record":      r,
		"Content":     &Content{ID: cid},
		"Occurrences": r.OccurrencesOf(cid),
	})
}

// sortedKeys 让模板中的 map 以确定顺序渲染。
func sortedKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
