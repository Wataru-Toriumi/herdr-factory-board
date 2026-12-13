// Package store はワークスペースごとのボードの保存と排他制御を担当する。
package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

type Store struct{ Dir string }

func ForWorkspace() (Store, error) {
	root, ws, socket := os.Getenv("HERDR_PLUGIN_STATE_DIR"), os.Getenv("HERDR_WORKSPACE_ID"), os.Getenv("HERDR_SOCKET_PATH")
	if root == "" || ws == "" || socket == "" {
		return Store{}, errors.New("Herdr のプラグインペインから起動してください")
	}
	key := sha256.Sum256([]byte(socket + "\x00" + ws))
	dir := filepath.Join(root, fmt.Sprintf("%x", key[:16]))
	return Store{Dir: dir}, os.MkdirAll(dir, 0700)
}

const schemaVersion = 1

type boardFile struct {
	SchemaVersion int
	board.State
}

func (s Store) Read() (board.State, error) {
	b, _, err := s.readBoard()
	return b, err
}

// readBoard は移行が必要なときだけ、デコード前の元データも返す。
func (s Store) readBoard() (board.State, []byte, error) {
	data, err := os.ReadFile(filepath.Join(s.Dir, "board.json"))
	if errors.Is(err, os.ErrNotExist) {
		return board.State{}, nil, nil
	}
	if err != nil {
		return board.State{}, nil, err
	}
	var file *boardFile
	err = json.Unmarshal(data, &file)
	if file != nil && (file.SchemaVersion < 0 || file.SchemaVersion > schemaVersion) {
		return board.State{}, nil, fmt.Errorf("board.json の保存形式 %d には対応していません。Factory Board を更新してから開き直してください", file.SchemaVersion)
	}
	if err != nil {
		return board.State{}, nil, err
	}
	if file == nil {
		return board.State{}, nil, errors.New("board.json にボードのデータがありません")
	}
	// 旧形式はメモリ上で移行し、ロック中の更新が成功したときだけ保存する。
	if file.SchemaVersion == 0 {
		for i := range file.Cards {
			c := &file.Cards[i]
			c.ScheduleID = c.SourceScheduleID()
			file.NextID = max(file.NextID, c.ID, c.ScheduleID)
		}
		for _, rule := range file.Schedules {
			file.NextID = max(file.NextID, rule.ID)
		}
		return file.State, data, nil
	}
	return file.State, nil, nil
}

// board.json を rename で置き換えても同じ inode をロックできるよう、専用のロックファイルを使う。
func (s Store) Lock(name string, nonblocking bool) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(s.Dir, name), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	mode := syscall.LOCK_EX
	if nonblocking {
		mode |= syscall.LOCK_NB
	}
	if err := syscall.Flock(int(f.Fd()), mode); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func (s Store) Edit(change func(*board.State) error) error {
	l, err := s.Lock("board.lock", false)
	if err != nil {
		return err
	}
	defer l.Close()
	b, original, err := s.readBoard()
	if err != nil {
		return err
	}
	if err := change(&b); err != nil {
		return err
	}
	if original != nil {
		if err := s.backupLegacyBoard(original); err != nil {
			return fmt.Errorf("移行前の %s を保存できません: %w", legacyBackup, err)
		}
	}
	return s.writeBoardFile(func(f *os.File) error {
		return json.NewEncoder(f).Encode(boardFile{SchemaVersion: schemaVersion, State: b})
	}, func(path string) error {
		return os.Rename(path, filepath.Join(s.Dir, "board.json"))
	})
}

const legacyBackup = "board.json.v0.bak"

func (s Store) backupLegacyBoard(data []byte) error {
	path := filepath.Join(s.Dir, legacyBackup)
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		err = s.writeBoardFile(func(f *os.File) error {
			// 厳しい umask でも、中断後に同じ権限で再利用できるようにする。
			if err := f.Chmod(0600); err != nil {
				return err
			}
			_, err := f.Write(data)
			return err
		}, func(tmp string) error {
			// 完成したファイルだけを公開し、既存の世代は置き換えない。
			return os.Link(tmp, path)
		})
		if err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		if err := checkLegacyBackup(path, info, data); err != nil {
			return err
		}
	}
	dir, err := os.Open(s.Dir)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

// バックアップ確定後に中断した場合、同じ原本なら再開できる。
func checkLegacyBackup(path string, info os.FileInfo, original []byte) error {
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		return errors.New("既存のバックアップの種類または権限を確認してください")
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(saved, original) {
		return errors.New("既存のバックアップと内容が異なります。別の場所へ保管してください")
	}
	return nil
}

func (s Store) writeBoardFile(write func(*os.File) error, publish func(string) error) error {
	f, err := os.CreateTemp(s.Dir, ".board-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = write(f)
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
	return publish(f.Name())
}

func (s Store) EditCard(id int, change func(*board.Card) error) error {
	return s.Edit(func(b *board.State) error {
		c, err := b.FindCard(id)
		if err != nil {
			return err
		}
		return change(c)
	})
}
