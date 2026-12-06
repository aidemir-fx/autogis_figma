package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gmt061/autogis-backend/internal/domain"
)

func TestNotificationMutationsRequireAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	checks := []struct {
		name string
		call func(*gin.Context)
	}{
		{"create", (&NotificationHandler{}).CreateNotification},
		{"delete", (&NotificationHandler{}).DeleteNotification},
		{"clear all", (&NotificationHandler{}).ClearAllNotifications},
		{"read admin scope", (&NotificationHandler{}).GetNotifications},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			request := httptest.NewRequest("POST", "/?role=admin_all", nil)
			response := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(response)
			ctx.Request = request
			ctx.Params = gin.Params{{Key: "id", Value: "notification-id"}}
			ctx.Set("user_id", "customer-id")
			ctx.Set("role", string(domain.RoleCustomer))

			check.call(ctx)
			if response.Code != 403 {
				t.Fatalf("expected 403 for non-admin, got %d", response.Code)
			}
		})
	}
}

func TestCreateActivityTypeRequiresAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	response := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(response)
	ctx.Request = httptest.NewRequest("POST", "/api/activity-types", nil)
	ctx.Set("user_id", "customer-id")
	ctx.Set("role", string(domain.RoleCustomer))

	(&SearchHandler{}).CreateActivityType(ctx)
	if response.Code != 403 {
		t.Fatalf("expected 403 for non-admin, got %d", response.Code)
	}
}
