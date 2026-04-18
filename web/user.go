package web

import "sort"

// User 代表一个用户，拥有多条记录。仅由 ID 标识。
type User struct {
	ID      string
	Records map[string]*Record
}

func NewUser(id string) *User {
	return &User{ID: id, Records: map[string]*Record{}}
}

func (u *User) AddRecord(r *Record) { u.Records[r.ID] = r }

func (u *User) GetRecord(id string) (*Record, bool) {
	r, ok := u.Records[id]
	return r, ok
}

func (u *User) SortedRecords() []*Record {
	out := make([]*Record, 0, len(u.Records))
	for _, r := range u.Records {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
