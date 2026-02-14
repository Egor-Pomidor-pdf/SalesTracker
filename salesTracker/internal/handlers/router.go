package handler

import (
	"net/http"

	"github.com/wb-go/wbf/ginext"
)

func NewRouter(txHandler * Handler) *ginext.Engine {
	router := ginext.New("release") //hardCode
	router.Use(ginext.Logger())
	router.Use(ginext.Recovery())
	router.GET("/health", txHandler.Health)
	router.POST("/items", txHandler.CreateTransaction)
	router.GET("/items", txHandler.ListTransactions)
	router.GET("/items/:id", txHandler.GetTransaction)
	router.PUT("/items/:id", txHandler.UpdateTransaction)
	router.DELETE("/items/:id", txHandler.DeleteTransaction)
	router.GET("/analytics", txHandler.GetAnalytics)
	router.StaticFS("/assets", http.FS(assetsFS))
	router.GET("/", txHandler.ServeIndex)


	return router
}
