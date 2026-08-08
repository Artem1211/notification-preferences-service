package preferences

import "database/sql"

func Wire(db *sql.DB) (*Service, *Handler) {
	repo := NewRepository(db)
	service := NewService(repo)
	return service, NewHandler(service)
}
