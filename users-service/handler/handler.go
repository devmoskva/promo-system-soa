


package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/example/promo-system/users-service/repository"
	"github.com/example/promo-system/users-service/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }




func (h *Handler) Register(r *gin.Engine) {
	api := r.Group("/api/v1")
	api.POST("/users/register", h.register)
	api.POST("/users/login", h.login)
	api.GET("/users/:id", h.getByID)
}



type registerReq struct {
	Email    string `json:"email" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type loginReq struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type userResp struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	CreatedAt int64  `json:"created_at"`
}

type errResp struct {
	Error string `json:"error"`
}



func (h *Handler) register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errResp{Error: "invalid body: " + err.Error()})
		return
	}
	u, err := h.svc.Register(c.Request.Context(), service.RegisterInput{
		Email: req.Email, Username: req.Username, Password: req.Password,
	})
	if err != nil {
		code, msg := mapServiceError(err)
		c.JSON(code, errResp{Error: msg})
		return
	}
	c.JSON(http.StatusCreated, userResp{
		ID:        u.ID,
		Email:     u.Email,
		Username:  u.Username,
		CreatedAt: u.CreatedAt.Unix(),
	})
}

func (h *Handler) login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errResp{Error: "invalid body: " + err.Error()})
		return
	}
	u, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		code, msg := mapServiceError(err)
		c.JSON(code, errResp{Error: msg})
		return
	}
	c.JSON(http.StatusOK, userResp{
		ID: u.ID, Email: u.Email, Username: u.Username, CreatedAt: u.CreatedAt.Unix(),
	})
}

func (h *Handler) getByID(c *gin.Context) {
	id := c.Param("id")
	u, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		code, msg := mapServiceError(err)
		c.JSON(code, errResp{Error: msg})
		return
	}
	c.JSON(http.StatusOK, userResp{
		ID: u.ID, Email: u.Email, Username: u.Username, CreatedAt: u.CreatedAt.Unix(),
	})
}



func mapServiceError(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrInvalidEmail),
		errors.Is(err, service.ErrInvalidUsername),
		errors.Is(err, service.ErrWeakPassword):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, service.ErrEmailTaken):
		return http.StatusConflict, err.Error()
	case errors.Is(err, service.ErrUserNotFound),
		errors.Is(err, repository.ErrNotFound):
		return http.StatusNotFound, err.Error()
	default:
		return http.StatusInternalServerError, "internal error"
	}
}
