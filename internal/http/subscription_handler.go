package http

import (
    "net/http"

    "SubscriptionService/internal/domain"
    "SubscriptionService/internal/service"
    "SubscriptionService/internal/storage"

    "github.com/gin-gonic/gin"
)

type SubscriptionHandler struct {
    service service.SubscriptionService
}

func NewSubscriptionHandler(service service.SubscriptionService) *SubscriptionHandler {
    return &SubscriptionHandler{service: service}
}

func (h *SubscriptionHandler) Register(api *gin.RouterGroup) {
    s := api.Group("/subscriptions")
    s.GET("", h.list)
    s.GET("/total", h.total)
    s.POST("", h.create)
    s.GET("/:id", h.get)
    s.PUT("/:id", h.update)
    s.DELETE("/:id", h.delete)
}

func (h *SubscriptionHandler) create(c *gin.Context) {
    var req struct {
        ServiceName string  `json:"service_name"`
        Price       int     `json:"price"`
        UserID      string  `json:"user_id"`
        StartDate   string  `json:"start_date"`
        EndDate     *string `json:"end_date"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid JSON"})
        return
    }
    created, err := h.service.Create(c, domain.CreateSubscriptionRequest{
        ServiceName: req.ServiceName,
        Price:       req.Price,
        UserID:      req.UserID,
        StartMonth:  req.StartDate,
        EndMonth:    req.EndDate,
    })
    if err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
        return
    }
    c.JSON(http.StatusCreated, created)
}

func (h *SubscriptionHandler) get(c *gin.Context) {
    id := c.Param("id")
    sub, err := h.service.GetByID(c, id)
    if err != nil {
        if err == storage.ErrNotFound {
            c.JSON(http.StatusNotFound, errorResponse{Error: "not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, errorResponse{Error: err.Error()})
        return
    }
    c.JSON(http.StatusOK, sub)
}

func (h *SubscriptionHandler) list(c *gin.Context) {
    userID := c.Query("user_id")
    serviceName := c.Query("service_name")
    items, err := h.service.List(c, userID, serviceName)
    if err != nil {
        c.JSON(http.StatusInternalServerError, errorResponse{Error: err.Error()})
        return
    }
    c.JSON(http.StatusOK, items)
}

func (h *SubscriptionHandler) update(c *gin.Context) {
    id := c.Param("id")
    var req struct {
        ServiceName string  `json:"service_name"`
        Price       int     `json:"price"`
        UserID      string  `json:"user_id"`
        StartDate   string  `json:"start_date"`
        EndDate     *string `json:"end_date"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid JSON"})
        return
    }
    updated, err := h.service.Update(c, id, domain.UpdateSubscriptionRequest{
        ServiceName: req.ServiceName,
        Price:       req.Price,
        UserID:      req.UserID,
        StartMonth:  req.StartDate,
        EndMonth:    req.EndDate,
    })
    if err != nil {
        if err == storage.ErrNotFound {
            c.JSON(http.StatusNotFound, errorResponse{Error: "not found"})
            return
        }
        c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
        return
    }
    c.JSON(http.StatusOK, updated)
}

func (h *SubscriptionHandler) delete(c *gin.Context) {
    id := c.Param("id")
    if err := h.service.Delete(c, id); err != nil {
        if err == storage.ErrNotFound {
            c.JSON(http.StatusNotFound, errorResponse{Error: "not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, errorResponse{Error: err.Error()})
        return
    }
    c.Status(http.StatusNoContent)
}

func (h *SubscriptionHandler) total(c *gin.Context) {
    from := c.Query("from")
    to := c.Query("to")
    userID := c.Query("user_id")
    serviceName := c.Query("service_name")
    total, err := h.service.CalculateTotal(c, from, to, userID, serviceName)
    if err != nil {
        c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"total": total})
}

type errorResponse struct {
    Error string `json:"error"`
}
