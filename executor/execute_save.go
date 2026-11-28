package executor

func (e *Executor) ExecuteSave() error {
	err := e.Database.Save("db.json")
	if err != nil {
		return err
	}
	return nil
}
