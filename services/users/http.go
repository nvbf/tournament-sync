package users

import (
	"context"
	"errors"
	"net/http"

	auth "firebase.google.com/go/v4/auth"
	"github.com/gin-gonic/gin"
	log "github.com/nvbf/tournament-sync/pkg/cloudlog"
)

// Router is the interface for a router.
type Router interface {
	GET(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes
	PUT(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes
}

// Users is the interface for the user administration service.
type Users interface {
	ListUsers(ctx context.Context, actorUID string) ([]User, error)
	SetRole(ctx context.Context, actorUID, targetUID string, role Role) (User, error)
}

// HTTPOptions contains all the options needed for the HTTP handler.
type HTTPOptions struct {
	// The service we provides the HTTP transport for.
	Service Users

	// The router instance to configure the HTTP routes.
	Router Router
}

// NewHTTPHandler creates a new HTTP handler. The router must use AuthMiddleware.
func NewHTTPHandler(opts HTTPOptions) {
	h := &httpHandler{opts}
	opts.Router.GET("/users", h.listHandler)
	opts.Router.PUT("/users/:uid/role", h.setRoleHandler)
}

type httpHandler struct {
	HTTPOptions
}

type setRoleRequest struct {
	Role Role `json:"role"`
}

func (h *httpHandler) listHandler(c *gin.Context) {
	token := c.MustGet("token").(*auth.Token)

	users, err := h.Service.ListUsers(c, token.UID)
	if err != nil {
		writeError(c, "listUsers", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *httpHandler) setRoleHandler(c *gin.Context) {
	token := c.MustGet("token").(*auth.Token)

	var request setRoleRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, "setUserRole", ErrInvalidRole)
		return
	}

	user, err := h.Service.SetRole(c, token.UID, c.Param("uid"), request.Role)
	if err != nil {
		writeError(c, "setUserRole", err)
		return
	}
	c.JSON(http.StatusOK, user)
}

func writeError(c *gin.Context, handler string, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrInvalidRole):
		status = http.StatusBadRequest
	case errors.Is(err, ErrForbidden), errors.Is(err, ErrOwnRole):
		status = http.StatusForbidden
	case errors.Is(err, ErrUserNotFound):
		status = http.StatusNotFound
	}

	fields := log.WithRequest(c, log.Fields{"handler": handler, "path": c.FullPath()})
	if status == http.StatusInternalServerError {
		log.Error("request failed", err, fields)
		err = errors.New("internal error")
	} else {
		fields["reason"] = err.Error()
		log.Warning("request rejected", fields)
	}
	c.AbortWithStatusJSON(status, gin.H{"error": err.Error()})
}
