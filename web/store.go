package web

import (
	"sort"
	"sync"
)

// Store 顶层容器：持有所有用户与全局配置。
// 层级：Store → User → Record → Stage → Item → Content。
type Store struct {
	mu         sync.RWMutex
	Users      map[string]*User
	CoreFields []string
}

func NewStore() *Store {
	return &Store{Users: map[string]*User{}}
}

func (s *Store) AddUser(u *User) {
	s.mu.Lock()
	s.Users[u.ID] = u
	s.mu.Unlock()
}

func (s *Store) GetUser(id string) (*User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.Users[id]
	return u, ok
}

func (s *Store) SortedUsers() []*User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*User, 0, len(s.Users))
	for _, u := range s.Users {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// FindRecord 通过 (userID, recordID) 联合查找。
func (s *Store) FindRecord(uid, rid string) (*User, *Record, bool) {
	u, ok := s.GetUser(uid)
	if !ok {
		return nil, nil, false
	}
	r, ok := u.GetRecord(rid)
	if !ok {
		return u, nil, false
	}
	return u, r, true
}

// Occurrence 描述某内容在某环节中的情况；若该环节没有此内容，Found=false。
type Occurrence struct {
	Stage *Stage
	Item  Item
	Found bool
}

// SetCoreFields 配置全局核心字段顺序（非核心字段仅在悬停时展示）。
func (s *Store) SetCoreFields(fields []string) {
	s.mu.Lock()
	s.CoreFields = append(s.CoreFields[:0], fields...)
	s.mu.Unlock()
}

// CoreKeys 按配置顺序返回 info 中存在的核心字段。
func (s *Store) CoreKeys(info map[string]interface{}) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, 0, len(s.CoreFields))
	for _, k := range s.CoreFields {
		if _, ok := info[k]; ok {
			out = append(out, k)
		}
	}
	return out
}

// RestKeys 返回 info 中非核心字段（按字典序）。
func (s *Store) RestKeys(info map[string]interface{}) []string {
	s.mu.RLock()
	coreSet := make(map[string]struct{}, len(s.CoreFields))
	for _, k := range s.CoreFields {
		coreSet[k] = struct{}{}
	}
	s.mu.RUnlock()
	out := make([]string, 0)
	for k := range info {
		if _, ok := coreSet[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
