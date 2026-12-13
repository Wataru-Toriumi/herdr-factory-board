package board

// ExecutionDir は担当エージェントが作業するディレクトリを返す。
func (c Card) ExecutionDir() string {
	return c.Dir
}
