package handler

import (
	"bagkontur.local/app/internal/domain"
	"bagkontur.local/app/internal/repository"
	"bagkontur.local/app/internal/service"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"strings"
)

type API struct {
	S         *service.Service
	JWTSecret string
}

func (a *API) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	v := r.Group("/api/v1")
	v.POST("/auth/login", a.login)
	p := v.Group("")
	p.Use(a.auth())
	p.GET("/me", a.me)
	p.GET("/tickets", a.listTickets)
	p.POST("/tickets", a.createTicket)
	p.GET("/tickets/:id", a.getTicket)
	p.PATCH("/tickets/:id", a.updateTicket)
	p.DELETE("/tickets/:id", a.deleteTicket)
	p.PATCH("/tickets/:id/status", a.status)
	p.GET("/users", a.listUsers)
	p.POST("/users", a.createUser)
	return r
}
func (a *API) auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if raw == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "authentication required"})
			return
		}
		tok, err := jwt.ParseWithClaims(raw, &domain.Claims{}, func(t *jwt.Token) (any, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(a.JWTSecret), nil
		})
		if err != nil || !tok.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid or expired token"})
			return
		}
		cl, ok := tok.Claims.(*domain.Claims)
		if !ok {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid token claims"})
			return
		}
		c.Set("userID", cl.Subject)
		c.Set("orgID", cl.OrganizationID)
		c.Set("role", string(cl.Role))
		c.Next()
	}
}
func ctx(c *gin.Context) (string, string, string) {
	u, _ := c.Get("userID")
	o, _ := c.Get("orgID")
	r, _ := c.Get("role")
	return u.(string), o.(string), r.(string)
}
func (a *API) login(c *gin.Context) {
	var in struct {
		OrganizationSlug string `json:"organizationSlug" binding:"required"`
		Email            string `json:"email" binding:"required,email"`
		Password         string `json:"password" binding:"required"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(400, gin.H{"error": "organizationSlug, email and password are required"})
		return
	}
	u, t, err := a.S.Login(c, in.OrganizationSlug, in.Email, in.Password)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"token": t, "user": u})
}
func (a *API) me(c *gin.Context) {
	u, org, _ := ctx(c)
	user, err := a.S.Store.UserByID(c, org, u)
	if err != nil {
		fail(c, err)
		return
	}
	user.PasswordHash = ""
	c.JSON(200, user)
}
func (a *API) listUsers(c *gin.Context) {
	_, org, role := ctx(c)
	if role != "admin" {
		c.JSON(403, gin.H{"error": "administrator role required"})
		return
	}
	users, err := a.S.Store.ListUsers(c, org)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, users)
}
func (a *API) createUser(c *gin.Context) {
	_, org, role := ctx(c)
	if role != "admin" {
		c.JSON(403, gin.H{"error": "administrator role required"})
		return
	}
	var in struct {
		Email    string      `json:"email" binding:"required,email"`
		FullName string      `json:"fullName" binding:"required"`
		Password string      `json:"password" binding:"required"`
		Role     domain.Role `json:"role" binding:"required"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(400, gin.H{"error": "email, fullName, password and role are required"})
		return
	}
	u, err := a.S.CreateUser(c, org, in.Email, in.FullName, in.Password, in.Role)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, u)
}
func (a *API) listTickets(c *gin.Context) {
	user, org, role := ctx(c)
	tickets, err := a.S.Store.Tickets(c, org, user, role == "employee")
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, tickets)
}
func (a *API) createTicket(c *gin.Context) {
	user, org, _ := ctx(c)
	var in service.NewTicket
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(400, gin.H{"error": "invalid ticket body"})
		return
	}
	t, err := a.S.CreateTicket(c, org, user, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, t)
}
func (a *API) getTicket(c *gin.Context) {
	user, org, role := ctx(c)
	t, err := a.S.Store.Ticket(c, org, c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	if role == "employee" && t.ReporterID != user {
		c.JSON(404, gin.H{"error": "ticket not found"})
		return
	}
	c.JSON(200, t)
}
func (a *API) updateTicket(c *gin.Context) {
	user, org, role := ctx(c)
	var in service.NewTicket
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(400, gin.H{"error": "title and description are required"})
		return
	}
	t, err := a.S.UpdateTicket(c, org, user, role, c.Param("id"), in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, t)
}
func (a *API) deleteTicket(c *gin.Context) {
	user, org, role := ctx(c)
	if err := a.S.DeleteTicket(c, org, user, role, c.Param("id")); err != nil {
		fail(c, err)
		return
	}
	c.Status(204)
}
func (a *API) status(c *gin.Context) {
	user, org, role := ctx(c)
	var in struct {
		Status string `json:"status" binding:"required"`
	}
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(400, gin.H{"error": "status is required"})
		return
	}
	t, err := a.S.ChangeStatus(c, org, user, role, c.Param("id"), in.Status)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, t)
}
func fail(c *gin.Context, err error) {
	if errors.Is(err, service.ErrForbidden) {
		c.JSON(403, gin.H{"error": "forbidden"})
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		c.JSON(409, gin.H{"error": "email already exists in this organization"})
		return
	}
	c.JSON(400, gin.H{"error": err.Error()})
}
