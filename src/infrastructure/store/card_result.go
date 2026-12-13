package store

import (
	"path/filepath"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func (s Store) CardResult(id int) (*board.Card, error) {
	b, err := s.Read()
	if err != nil {
		return nil, err
	}
	c, missing := b.FindCard(id)
	if missing == nil {
		return c, nil
	}
	// 移行中に旧ファイルが退避されても、続けて読む分割ファイルに同じ番号がある。
	legacy, err := readArchiveFile(filepath.Join(s.Dir, "archive.json"))
	if err != nil {
		return nil, err
	}
	archived, err := readArchiveFile(s.archivePath(id))
	if err != nil {
		return nil, err
	}
	if card, ok := archived[id]; ok {
		return &card, nil
	}
	if card, ok := legacy[id]; ok {
		return &card, nil
	}
	return nil, missing
}
