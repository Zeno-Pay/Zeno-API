package server

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/sammyklan3/zeno/internal/api"
	"github.com/sammyklan3/zeno/internal/config"
	"github.com/sammyklan3/zeno/internal/db"
)

func Start(cfg *config.Config, repos *db.Repositories) {
	r := gin.Default()

	api.RegisterRoutes(r, repos)

	addr := fmt.Sprintf(":%s", cfg.Port)
	r.Run(addr)
}