package handlers

import (
	"github.com/mock/go-oneroster-mock/internal/auth"
	"github.com/mock/go-oneroster-mock/internal/data"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Repo *data.Repository
}

// Helper to enrich span with audit data
func addAuditAttributes(c *gin.Context, span trace.Span) {
	// These are set by AuthMiddleware
	if role, exists := c.Get("role"); exists {
		span.SetAttributes(attribute.String("audit.actor.role", role.(string)))
	}
	if uid, exists := c.Get("user_id"); exists {
		span.SetAttributes(attribute.String("audit.actor.id", uid.(string)))
	}
	span.SetAttributes(attribute.String("audit.client_ip", c.ClientIP()))
}

// Login LoginHandler generates test tokens
// @Summary Login to get a JWT token
// @Tags Auth
// @Param username query string true "User ID (e.g., STU-10485 or admin)"
// @Param role query string true "Role (admin or student)"
// @Success 200 {object} map[string]string
// @Router /login [post]
func (h *Handler) Login(c *gin.Context) {
	span := trace.SpanFromContext(c.Request.Context())
	user := c.Query("username")
	role := c.Query("role")
	span.AddEvent("login_attempt", trace.WithAttributes(
		attribute.String("username", user),
		attribute.String("role_claimed", role),
	))
	token, _ := auth.GenerateToken(user, role)
	span.SetAttributes(attribute.Bool("audit.success", true))
	c.JSON(http.StatusOK, gin.H{"token": token})
}

// ReloadData (Hidden)
func (h *Handler) ReloadData(c *gin.Context) {
	err := h.Repo.LoadFromFiles("./data/teacher.json")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "Reloaded"})
}
