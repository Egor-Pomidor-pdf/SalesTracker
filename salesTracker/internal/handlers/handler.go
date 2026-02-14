package handler

import (
	"fmt"
	"io/fs"
	"net/http"

	"github.com/Egor-Pomidor-pdf/SalesTracker/salestracker/internal/service"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

type Handler struct {
	service service.Services
}

func NewHandler(srv *service.Services) *Handler {
	return &Handler{service: *srv}
}

func (h *Handler) CreateTransaction(c *ginext.Context) {
	var req service.CreateTransactionRequest

	// Парсинг JSON
	if err := c.BindJSON(&req); err != nil {
		zlog.Logger.Err(err).Msg("CreateTransaction: invalid request body")

		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{
			"error": fmt.Sprintf("invalid body (parsing): %s", err.Error()),
		})
		return
	}

	// Вызов сервиса
	tx, err := h.service.Transaction.CreateTransaction(c.Request.Context(), &req)
	if err != nil {
		zlog.Logger.Err(err).Msg("CreateTransaction: service failed")

		c.AbortWithStatusJSON(http.StatusConflict, ginext.H{
			"error": fmt.Sprintf("couldn't perform operation: %s", err.Error()),
		})
		return
	}

	// Успешный ответ
	c.JSON(http.StatusCreated, tx)
}

func (h *Handler) GetTransaction(c *ginext.Context) {
	txID := c.Param("id")
	userID := c.Query("user_id")

	if txID == "" || userID == "" {
		zlog.Logger.Error().Msg("GetTransaction: missing id or user_id")

		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{
			"error": "id and user_id are required",
		})
		return
	}

	tx, err := h.service.Transaction.GetTransaction(c.Request.Context(), txID, userID)
	if err != nil {
		zlog.Logger.Err(err).Msg("GetTransaction: service failed")

		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, tx)
}

func (h *Handler) ListTransactions(c *ginext.Context) {
	userID := c.Query("user_id")
	sortBy := c.Query("sort_by")
	sortDir := c.Query("sort_dir")

	if userID == "" {
		zlog.Logger.Error().Msg("ListTransactions: missing user_id")

		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{
			"error": "user_id is required",
		})
		return
	}

	txs, err := h.service.Transaction.ListTransactions(c.Request.Context(), userID, sortBy, sortDir)
	if err != nil {
		zlog.Logger.Err(err).Msg("ListTransactions: service failed")

		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ginext.H{
		"data":  txs,
		"count": len(txs),
	})
}

func (h *Handler) UpdateTransaction(c *ginext.Context) {
	txID := c.Param("id")
	if txID == "" {
		zlog.Logger.Error().Msg("UpdateTransaction: missing id")

		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{
			"error": "id is required",
		})
		return
	}

	var req service.UpdateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zlog.Logger.Err(err).Msg("UpdateTransaction: invalid request body")

		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{
			"error": fmt.Sprintf("invalid body: %s", err.Error()),
		})
		return
	}

	req.ID = txID

	if err := h.service.Transaction.UpdateTransaction(c.Request.Context(), &req); err != nil {
		zlog.Logger.Err(err).Msg("UpdateTransaction: service failed")

		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ginext.H{
		"status": "success",
	})
}

func (h *Handler) DeleteTransaction(c *ginext.Context) {
	txID := c.Param("id")
	userID := c.Query("user_id")

	if txID == "" || userID == "" {
		zlog.Logger.Error().Msg("DeleteTransaction: missing id or user_id")

		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{
			"error": "id and user_id are required",
		})
		return
	}

	if err := h.service.Transaction.DeleteTransaction(c.Request.Context(), txID, userID); err != nil {
		zlog.Logger.Err(err).Msg("DeleteTransaction: service failed")

		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ginext.H{
		"status": "success",
	})
}

func (h *Handler) GetAnalytics(c *ginext.Context) {
	userID := c.Query("user_id")
	from := c.Query("from")
	to := c.Query("to")
	groupBy := c.Query("group_by")

	if userID == "" || from == "" || to == "" {
		zlog.Logger.Error().Msg("GetAnalytics: missing required query params")

		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{
			"error": "user_id, from and to are required",
		})
		return
	}

	if groupBy != "" {
		rows, err := h.service.Analytics.GetGrouped(c.Request.Context(), userID, from, to, groupBy)
		if err != nil {
			zlog.Logger.Err(err).Msg("GetAnalytics: grouped analytics failed")

			c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, rows)
		return
	}

	analytics, err := h.service.Analytics.GetAnalytics(c.Request.Context(), userID, from, to)
	if err != nil {
		zlog.Logger.Err(err).Msg("GetAnalytics: analytics failed")

		c.AbortWithStatusJSON(http.StatusInternalServerError, ginext.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *Handler) Health(c *ginext.Context) {
	c.JSON(http.StatusOK, ginext.H{
		"status": "ok",
	})
}

func (h *Handler) ServeIndex(c *ginext.Context) {
	data, err := fs.ReadFile(assetsFS, "index.html")
	if err != nil {
		c.String(http.StatusInternalServerError, "index file not found")
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}