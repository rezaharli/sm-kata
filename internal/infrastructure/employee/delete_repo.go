package employee

import (
	"database/sql"

	"incubyte-sm-kata-rezaharli/internal/infrastructure/db"
)

type DeleteRepo struct {
	DB     *sql.DB
	logger db.OpLogger
}

func (r *DeleteRepo) Delete(id int) (bool, error) {
	res, err := r.DB.Exec(`DELETE FROM employees WHERE id = ?`, id)
	if err != nil {
		r.logger.Error("delete", err)
		return false, err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		r.logger.Error("delete", err)
		return false, err
	}
	return rows > 0, nil
}
