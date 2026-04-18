package web

import "sort"

// Record 代表一个用户下的一条记录，拥有一组 Stage。
// 之前直接挂在 Store 上的 Stage 相关方法，现在移到 Record 上。
type Record struct {
	ID     string
	Stages map[string]*Stage
}

func NewRecord(id string) *Record {
	return &Record{ID: id, Stages: map[string]*Stage{}}
}

func (r *Record) AddStage(st *Stage) { r.Stages[st.ID] = st }

func (r *Record) SortedStages() []*Stage {
	out := make([]*Stage, 0, len(r.Stages))
	for _, st := range r.Stages {
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out
}

// DerivedContents 从本记录所有环节的 Items 中按 ContentID 聚合去重。
func (r *Record) DerivedContents() []*Content {
	seen := map[string]struct{}{}
	for _, st := range r.Stages {
		for _, it := range st.Items {
			seen[it.ContentID] = struct{}{}
		}
	}
	out := make([]*Content, 0, len(seen))
	for id := range seen {
		out = append(out, &Content{ID: id})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (r *Record) HasContent(id string) bool {
	for _, st := range r.Stages {
		for _, it := range st.Items {
			if it.ContentID == id {
				return true
			}
		}
	}
	return false
}

func (r *Record) StageItems(stageID string) (*Stage, []Item, bool) {
	st, ok := r.Stages[stageID]
	if !ok {
		return nil, nil, false
	}
	items := make([]Item, len(st.Items))
	copy(items, st.Items)
	sort.Slice(items, func(i, j int) bool { return items[i].Order < items[j].Order })
	return st, items, true
}

func (r *Record) OccurrencesOf(contentID string) []Occurrence {
	stages := make([]*Stage, 0, len(r.Stages))
	for _, st := range r.Stages {
		stages = append(stages, st)
	}
	sort.Slice(stages, func(i, j int) bool { return stages[i].Order < stages[j].Order })

	out := make([]Occurrence, 0, len(stages))
	for _, st := range stages {
		var found bool
		var hit Item
		for _, it := range st.Items {
			if it.ContentID == contentID {
				hit = it
				found = true
				break
			}
		}
		out = append(out, Occurrence{Stage: st, Item: hit, Found: found})
	}
	return out
}
