package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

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
	lock, err := s.Lock("archive.lock", true)
	if err != nil {
		return 0, fmt.Errorf("退避を開始できません: %w", err)
	}
	defer lock.Close()
	b, err := s.Read()
	if err != nil {
		return 0, err
	}
	move := archiveCandidates(b)
	// 分割ファイルの書き込み中も、別のペインやワーカーはボードを更新できる。
	if err := s.saveArchive(move); err != nil || len(move) == 0 {
		return 0, err
	}
	return s.removeArchived(move)
}

func (s Store) removeArchived(saved map[int]board.Card) (int, error) {
	count := 0
	err := s.Edit(func(b *board.State) error {
		// 退避中に再試行・変更されたカードと、直近100件に戻ったカードは残す。
		current := archiveCandidates(*b)
		b.Projects = b.ProjectDirs()
		b.Cards = slices.DeleteFunc(b.Cards, func(c board.Card) bool {
			old, copied := saved[c.ID]
			_, eligible := current[c.ID]
			if copied && eligible && c.Equal(old) {
				count++
				return true
			}
			return false
		})
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

const archiveBlockSize = 256

func (s Store) archivePath(id int) string {
	return filepath.Join(s.Dir, fmt.Sprintf("archive-%d.json", (id-1)/archiveBlockSize))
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
		return nil, fmt.Errorf("退避先の %s が空です", filepath.Base(path))
	}
	return cards, nil
}

func (s Store) saveArchive(move map[int]board.Card) error {
	legacy := filepath.Join(s.Dir, "archive.json")
	cards, err := readArchiveFile(legacy)
	if err != nil {
		return err
	}
	migrating := len(cards) != 0
	maps.Copy(cards, move)
	blocks := make(map[string][]int)
	for id := range cards {
		path := s.archivePath(id)
		blocks[path] = append(blocks[path], id)
	}
	for path, ids := range blocks {
		block, err := readArchiveFile(path)
		if err != nil {
			return err
		}
		for _, id := range ids {
			block[id] = cards[id]
		}
		if err := writeArchiveFile(path, block); err != nil {
			return err
		}
	}
	// すべての分割ファイルを確定してから旧形式を退ける。中断時は再実行できる。
	if migrating {
		if _, err := os.Lstat(legacy+".bak"); err == nil {
			return errors.New("移行前の archive.json.bak があるため上書きできません")
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return os.Rename(legacy, legacy+".bak")
	}
	return nil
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
	cards, err := readArchiveFile(filepath.Join(s.Dir, "archive.json"))
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "archive-") || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		block, err := readArchiveFile(filepath.Join(s.Dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		maps.Copy(cards, block)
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
