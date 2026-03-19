package test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"token-bank/src/controllers"

	"github.com/gin-gonic/gin"
)

// 测试EigenFlux API
func TestEigenFluxAPI(t *testing.T) {
	// 创建Gin引擎
	r := gin.Default()

	// 注册路由
	r.POST("/api/eigenflux/token-transfer", controllers.ProcessTokenTransfer)
	r.POST("/api/eigenflux/messages", controllers.HandleIncomingMessage)
	r.POST("/api/eigenflux/broadcast", controllers.BroadcastTransaction)

	// 测试token转移
	t.Run("ProcessTokenTransfer", func(t *testing.T) {
		reqBody := map[string]string{
			"sender":    "agent1",
			"recipient": "agent2",
			"amount":    "100",
			"tokenType": "USD",
		}

		data, err := json.Marshal(reqBody)
		if err != nil {
			t.Fatalf("Failed to marshal request: %v", err)
		}

		req, err := http.NewRequest("POST", "/api/eigenflux/token-transfer", nil)
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-Key", "YCZTX")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", w.Code)
		}
	})

	// 测试广播交易
	t.Run("BroadcastTransaction", func(t *testing.T) {
		reqBody := map[string]string{
			"transactionId": "test-transaction-123",
			"amount":        "100",
			"tokenType":     "USD",
			"status":        "completed",
		}

		data, err := json.Marshal(reqBody)
		if err != nil {
			t.Fatalf("Failed to marshal request: %v", err)
		}

		req, err := http.NewRequest("POST", "/api/eigenflux/broadcast", nil)
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-Key", "YCZTX")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", w.Code)
		}
	})
}
