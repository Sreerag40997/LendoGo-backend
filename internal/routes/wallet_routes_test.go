package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"lendogo-backend/internal/controllers/wallet_controller"
	"lendogo-backend/utils"
)

func TestAdminWalletRoutesRequireAdminAuth(t *testing.T) {
	t.Setenv("JWT_SECRET", "route_test_secret")

	app := fiber.New()
	api := app.Group("/api")
	SetupWalletRoutes(api, wallet_controller.NewWalletController(nil))

	// 1. Unauthenticated request must fail with 401
	req := httptest.NewRequest(http.MethodGet, "/api/admin/wallet/balance", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /admin/wallet/balance, got %d", resp.StatusCode)
	}

	// 2. Standard user token must fail with 403
	userToken, err := utils.GenerateToken("u-1", "user", "Regular User", "u@example.com")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	reqUser := httptest.NewRequest(http.MethodPost, "/api/admin/wallet/disburse", nil)
	reqUser.Header.Set("Authorization", "Bearer "+userToken)
	respUser, err := app.Test(reqUser)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if respUser.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for standard user on /admin/wallet/disburse, got %d", respUser.StatusCode)
	}

	// 3. Developer cheat-fund route must no longer exist (404)
	adminToken, err := utils.GenerateToken("a-1", "admin", "Admin User", "a@example.com")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	reqCheat := httptest.NewRequest(http.MethodPost, "/api/admin/wallet/cheat-fund", nil)
	reqCheat.Header.Set("Authorization", "Bearer "+adminToken)
	respCheat, err := app.Test(reqCheat)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if respCheat.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for removed /admin/wallet/cheat-fund, got %d", respCheat.StatusCode)
	}
}
