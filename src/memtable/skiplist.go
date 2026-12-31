package memtable

import (
	"kv-engine/src/model"
	"math/rand"
)

type node struct {
	rec  model.Record
	next []*node
}

type skipList struct {
	head *node
	size int
}

func newSkipList(maxLevel int) *skipList {
	return &skipList{head: &node{next: make([]*node, maxLevel)}}
}

func (s *skipList) find(key string) []*node {
	prev := make([]*node, len(s.head.next))
	cur := s.head
	for i := len(s.head.next) - 1; i >= 0; i-- {
		for cur.next[i] != nil && cur.next[i].rec.Key < key {
			cur = cur.next[i]
		}
		prev[i] = cur
	}
	return prev
}

func (s *skipList) Put(r model.Record) {
	prev := s.find(r.Key)
	if n := prev[0].next[0]; n != nil && n.rec.Key == r.Key {
		n.rec = r
		return
	}
	level := 1
	for level < len(s.head.next) && rand.Intn(2) == 0 {
		level++
	}
	n := &node{rec: r, next: make([]*node, level)}
	for i := 0; i < level; i++ {
		n.next[i] = prev[i].next[i]
		prev[i].next[i] = n
	}
	s.size++
}

func (s *skipList) Get(key string) (model.Record, bool) {
	if n := s.find(key)[0].next[0]; n != nil && n.rec.Key == key {
		return n.rec, true
	}
	return model.Record{}, false
}

func (s *skipList) Len() int { return s.size }

func (s *skipList) Sorted() []model.Record {
	out := make([]model.Record, 0, s.size)
	for n := s.head.next[0]; n != nil; n = n.next[0] {
		out = append(out, n.rec)
	}
	return out
}
