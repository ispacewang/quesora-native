// The local exam draft stays separate from recorded results and imported backups.
package storage

// ExamDraft returns the saved active session. Missing data is reported as sql.ErrNoRows.
func (s *Store) ExamDraft() (string, error) {
	var payload string
	err := s.db.QueryRow("SELECT payload FROM exam_draft WHERE slot=1").Scan(&payload)
	return payload, err
}

// SaveExamDraft preserves a newer session if another window started a later exam.
func (s *Store) SaveExamDraft(id, payload string) error {
	_, err := s.db.Exec("INSERT INTO exam_draft(slot,session,payload) VALUES(1,?,?) ON CONFLICT(slot) DO UPDATE SET session=excluded.session,payload=excluded.payload WHERE exam_draft.session<=excluded.session", id, payload)
	return err
}

func (s *Store) DeleteExamDraft(id string) error {
	_, err := s.db.Exec("DELETE FROM exam_draft WHERE slot=1 AND session=?", id)
	return err
}

// SaveExamResult records the final grade and clears only its own unfinished draft.
func (s *Store) SaveExamResult(id, payload string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", "exam:"+id, payload); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM exam_draft WHERE slot=1 AND session=?", id); err != nil {
		return err
	}
	return tx.Commit()
}
