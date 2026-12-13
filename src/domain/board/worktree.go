package board

type Worktree struct {
	Root, Dir, Branch, Base string
}

// ExecutionDir は担当エージェントが作業するディレクトリを返す。
func (c Card) ExecutionDir() string {
	if c.Worktree != nil {
		return c.Worktree.Dir
	}
	return c.Dir
}
