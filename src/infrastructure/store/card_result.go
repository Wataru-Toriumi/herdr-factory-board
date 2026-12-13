package store

import "github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"

func (s Store) CardResult(id int) (*board.Card, error) {
	b, err := s.Read()
	if err != nil {
		return nil, err
	}
	return b.FindCard(id)
}
