// Package board はボードに保存するカード、予定、プロジェクトの状態を扱う。
package board

import (
	"fmt"
	"slices"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
)

type State struct {
	ProjectAgents map[string]string `json:",omitempty"`
	DefaultAgent  string            `json:",omitempty"`
	NextID        int
	Dir           string
	Cards         []Card
	Schedules     []schedule.Rule
	Projects      []string `json:",omitempty"`
}

func (b *State) allocateID() int {
	b.NextID++
	return b.NextID
}

func (b *State) NewCard(prompt, dir, source string) *Card {
	b.Cards = append(b.Cards, Card{ID: b.allocateID(), Prompt: prompt, Dir: dir, Source: source, Status: Todo})
	return &b.Cards[len(b.Cards)-1]
}

// AddSchedule はカードと共通の通し番号を付けて予定を登録する。
func (b *State) AddSchedule(rule schedule.Rule) int {
	rule.ID = b.allocateID()
	b.Schedules = append(b.Schedules, rule)
	return rule.ID
}

func (b State) ScheduleByID(id int) (schedule.Rule, bool) {
	i := schedule.IndexByID(b.Schedules, id)
	if i < 0 {
		return schedule.Rule{}, false
	}
	return b.Schedules[i], true
}

func (b State) HasDueSchedule(now time.Time) bool {
	for _, r := range b.Schedules {
		if r.Due(now) {
			return true
		}
	}
	return false
}

// HasScheduleWorker は同じ予定に起動中または実行中のワーカーがあるかを返す。
func (b State) HasScheduleWorker(id int) bool {
	if id == 0 {
		return false
	}
	for i := range b.Cards {
		c := &b.Cards[i]
		if (c.Status == Starting || c.Status == Running) && c.SourceScheduleID() == id {
			return true
		}
	}
	return false
}

func (b State) HasPendingSchedule(id int) bool {
	for i := range b.Cards {
		c := &b.Cards[i]
		if c.Status == Todo && c.SourceScheduleID() == id {
			return true
		}
	}
	return false
}

func (b State) busyScheduleIDs() map[int]bool {
	busy := make(map[int]bool)
	for i := range b.Cards {
		c := &b.Cards[i]
		switch c.Status {
		case Todo, Starting, Running:
			if id := c.SourceScheduleID(); id != 0 {
				busy[id] = true
			}
		}
	}
	return busy
}

// RecordDueSchedules は前回分が残っている予定も時刻を進め、見送った回を繰り越さない。
func (b *State) RecordDueSchedules(now time.Time, stopping map[int]bool) {
	busy := b.busyScheduleIDs()
	for i := range b.Schedules {
		r := &b.Schedules[i]
		if !r.Due(now) {
			continue
		}
		source := r.RecordOccurrence(now)
		if busy[r.ID] || stopping[r.ID] {
			continue
		}
		card := b.NewCard(r.Prompt, r.Dir, source)
		card.ScheduleID, card.Agent = r.ID, r.Agent
	}
}

func (b *State) FindCard(id int) (*Card, error) {
	for i := range b.Cards {
		if b.Cards[i].ID == id {
			return &b.Cards[i], nil
		}
	}
	return nil, fmt.Errorf("カード #%d がありません", id)
}

// 旧版の作業先と履歴もプロジェクトとして扱う。カードや予定の書き換えは不要。
func (b State) ProjectDirs() []string {
	seen := make(map[string]bool)
	add := func(dir string) {
		if dir != "" {
			seen[dir] = true
		}
	}
	add(b.Dir)
	for _, dir := range b.Projects {
		add(dir)
	}
	for _, c := range b.Cards {
		add(c.Dir)
	}
	for _, r := range b.Schedules {
		add(r.Dir)
	}
	dirs := make([]string, 0, len(seen))
	for dir := range seen {
		dirs = append(dirs, dir)
	}
	slices.Sort(dirs)
	return dirs
}
