package employee

import "database/sql"

type DeleteRepo struct {
	DB *sql.DB
}

func (r *DeleteRepo) Delete(id int) (bool, error) {
	res, err := r.DB.Exec(`DELETE FROM employees WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}
