package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"auth-service/internal/config"
	"auth-service/internal/database"
	"auth-service/internal/handlers"
	"auth-service/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestEnvironment(t *testing.T) (*gin.Engine, *services.AuthService) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Load test config
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port: "8081",
			Host: "localhost",
		},
		Database: config.DatabaseConfig{
			Driver:   "sqlite3",
			DBName:   ":memory:", // Use in-memory database for tests
			MaxConns: 5,
		},
		JWT: config.JWTConfig{
			SecretKey: "test-secret-key",
			Expiry:    1, // 1 hour for tests
		},
	}

	// Initialize database
	db, err := database.InitDB(cfg)
	assert.NoError(t, err)

	// Initialize service
	authService := services.NewAuthService(db, cfg)

	// Initialize handler
	authHandler := handlers.NewAuthHandler(authService)

	// Setup router
	r := gin.New()
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/validate", authHandler.ValidateToken)
	}

	return r, authService
}

func TestRegister(t *testing.T) {
	r, _ := setupTestEnvironment(t)

	tests := []struct {
		name           string
		payload        map[string]interface{}
		expectedStatus int
		expectedError  bool
	}{
		{
			name: "Valid registration",
			payload: map[string]interface{}{
				"username": "testuser",
				"email":    "test@example.com",
				"password": "password123",
			},
			expectedStatus: http.StatusCreated,
			expectedError:  false,
		},
		{
			name: "Invalid email",
			payload: map[string]interface{}{
				"username": "testuser",
				"email":    "invalid-email",
				"password": "password123",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name: "Short password",
			payload: map[string]interface{}{
				"username": "testuser",
				"email":    "test@example.com",
				"password": "123",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name: "Missing username",
			payload: map[string]interface{}{
				"email":    "test@example.com",
				"password": "password123",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payloadBytes, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(payloadBytes))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if !tt.expectedError {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response["success"].(bool))
				assert.Contains(t, response, "data")
			}
		})
	}
}

func TestLogin(t *testing.T) {
	r, _ := setupTestEnvironment(t)

	// First register a user
	registerPayload := map[string]interface{}{
		"username": "testuser",
		"email":    "test@example.com",
		"password": "password123",
	}
	registerBytes, _ := json.Marshal(registerPayload)
	registerReq := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(registerBytes))
	registerReq.Header.Set("Content-Type", "application/json")
	registerW := httptest.NewRecorder()
	r.ServeHTTP(registerW, registerReq)

	tests := []struct {
		name           string
		payload        map[string]interface{}
		expectedStatus int
		expectedError  bool
	}{
		{
			name: "Valid login with username",
			payload: map[string]interface{}{
				"username": "testuser",
				"password": "password123",
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name: "Valid login with email",
			payload: map[string]interface{}{
				"email":    "test@example.com",
				"password": "password123",
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name: "Invalid password",
			payload: map[string]interface{}{
				"username": "testuser",
				"password": "wrongpassword",
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  true,
		},
		{
			name: "User not found",
			payload: map[string]interface{}{
				"username": "nonexistent",
				"password": "password123",
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  true,
		},
		{
			name: "Missing credentials",
			payload: map[string]interface{}{
				"username": "testuser",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payloadBytes, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(payloadBytes))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if !tt.expectedError {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response["success"].(bool))
				assert.Contains(t, response, "data")
			}
		})
	}
}

func TestValidateToken(t *testing.T) {
	r, _ := setupTestEnvironment(t)

	// First register and login to get a token
	registerPayload := map[string]interface{}{
		"username": "testuser",
		"email":    "test@example.com",
		"password": "password123",
	}
	registerBytes, _ := json.Marshal(registerPayload)
	registerReq := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(registerBytes))
	registerReq.Header.Set("Content-Type", "application/json")
	registerW := httptest.NewRecorder()
	r.ServeHTTP(registerW, registerReq)

	var registerResponse map[string]interface{}
	json.Unmarshal(registerW.Body.Bytes(), &registerResponse)
	token := registerResponse["data"].(map[string]interface{})["token"].(string)

	tests := []struct {
		name           string
		token          string
		expectedStatus int
		expectedValid  bool
	}{
		{
			name:           "Valid token",
			token:          token,
			expectedStatus: http.StatusOK,
			expectedValid:  true,
		},
		{
			name:           "Invalid token",
			token:          "invalid.token.here",
			expectedStatus: http.StatusOK,
			expectedValid:  false,
		},
		{
			name:           "Empty token",
			token:          "",
			expectedStatus: http.StatusBadRequest,
			expectedValid:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := map[string]interface{}{
				"token": tt.token,
			}
			payloadBytes, _ := json.Marshal(payload)
			req := httptest.NewRequest("POST", "/auth/validate", bytes.NewBuffer(payloadBytes))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response["success"].(bool))

				data := response["data"].(map[string]interface{})
				assert.Equal(t, tt.expectedValid, data["valid"].(bool))
			}
		})
	}
}
