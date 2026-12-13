package store

import "github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"

func (s Store) CardResult(id int) (*board.Card, error) {
	b, err := s.Read()
	if err != nil {
		return nil, err
	}
	c, missing := b.FindCard(id)
	if missing == nil {
		return c, nil
	}
	archived, err := s.readArchive()
	if err != nil {
		return nil, err
	}
	if card, ok := archived[id]; ok {
		return &card, nil
	}
	return nil, missing
}
