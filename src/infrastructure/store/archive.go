package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

const retainedRuns = 100

func archiveCandidates(b board.State) map[int]board.Card {
	seen := make(map[int]int)
	move := make(map[int]board.Card)
	for i := len(b.Cards) - 1; i >= 0; i-- {
		c := b.Cards[i]
		id := c.SourceScheduleID()
		if id <= 0 {
			continue
		}
		switch c.Status {
		case board.Done, board.Failed, board.Canceled:
			seen[id]++
			if seen[id] > retainedRuns {
				move[c.ID] = c
			}
		}
	}
	return move
}

// ArchiveRuns は予定ごとに新しい終了済みカードを残し、古い分を退避する。
func (s Store) ArchiveRuns() (int, error) {
	count := 0
	err := s.Edit(func(b *board.State) error {
		move := archiveCandidates(*b)
		if len(move) == 0 {
			return nil
		}
		// 退避先を先に確定する。中断後も同じ番号に上書きし、現役のカードを優先する。
		if err := s.saveArchive(move); err != nil {
			return err
		}
		count = len(move)
		b.Projects = b.ProjectDirs()
		b.Cards = slices.DeleteFunc(b.Cards, func(c board.Card) bool { _, ok := move[c.ID]; return ok })
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s Store) readArchive() (map[int]board.Card, error) {
	return readArchiveFile(filepath.Join(s.Dir, "archive.json"))
}

func readArchiveFile(path string) (map[int]board.Card, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return make(map[int]board.Card), nil
	}
	if err != nil {
		return nil, err
	}
	var cards map[int]board.Card
	if err := json.Unmarshal(data, &cards); err != nil {
		return nil, err
	}
	if cards == nil {
		return nil, errors.New("退避先の archive.json が空です")
	}
	return cards, nil
}

func (s Store) saveArchive(move map[int]board.Card) error {
	cards, err := s.readArchive()
	if err != nil {
		return err
	}
	for id, c := range move {
		cards[id] = c
	}
	return writeArchiveFile(filepath.Join(s.Dir, "archive.json"), cards)
}

func writeArchiveFile(path string, cards map[int]board.Card) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".archive-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(cards)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func (s Store) ArchivedRuns(scheduleID int) ([]board.Card, error) {
	b, err := s.Read()
	if err != nil {
		return nil, err
	}
	cards, err := s.readArchive()
	if err != nil {
		return nil, err
	}
	for _, c := range b.Cards {
		delete(cards, c.ID)
	}
	var runs []board.Card
	for _, c := range cards {
		if c.SourceScheduleID() == scheduleID {
			runs = append(runs, c)
		}
	}
	slices.SortFunc(runs, func(a, b board.Card) int { return b.ID - a.ID })
	return runs, nil
}
