// 应用启动版本独立于题库和学习设置。恢复旧备份不会倒退本机的公告状态。
package storage

// RegisterAppVersion 原子记录首次启动的版本，并返回之前记录的版本。
// 多个进程同时启动同一版本时，只有第一个写入者收到 first=true。
func (s *Store) RegisterAppVersion(version string) (previous []string, first bool, err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	result, err := tx.Exec("INSERT INTO app_versions(version) VALUES (?) ON CONFLICT(version) DO NOTHING", version)
	if err != nil {
		return nil, false, err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return nil, false, err
	}
	if inserted == 0 {
		return nil, false, tx.Commit()
	}
	rows, err := tx.Query("SELECT version FROM app_versions WHERE version <> ?", version)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, false, err
		}
		previous = append(previous, version)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return previous, true, nil
}
