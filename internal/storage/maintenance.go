package storage

func (s *Store) Compact() error {
	if err := s.Snapshot(); err != nil {
		return err
	}
	if err := s.journal.Truncate(); err != nil {
		return err
	}
	return nil
}

