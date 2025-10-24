package api

import (
	"github.com/gin-gonic/gin"
	db "github.com/hanifsyahsn/simple_market/db/sqlc"
	"github.com/hanifsyahsn/simple_market/util"
)

type Server struct {
	store  db.Store
	router *gin.Engine
	config util.Config
}

func NewServer(store db.Store, config util.Config) *Server {
	server := &Server{store: store}
	router := gin.Default()

	router.POST("/orders", server.createOrder)
	router.GET("/orders/:id", server.getOrder)

	router.POST("/jobs/settlement", server.createJob)
	router.GET("/jobs/:id", server.getJob)
	router.PATCH("/jobs/:id", server.cancelJob)

	server.router = router
	server.config = config

	return server
}

func (server *Server) Start(address string) error {
	return server.router.Run(address)
}
