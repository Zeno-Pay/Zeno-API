package handlers

import "github.com/sammyklan3/zeno/internal/db"

type Handler struct {
	Repos *db.Repositories
}

func New(repos *db.Repositories) *Handler {
	return &Handler{Repos: repos}
}
