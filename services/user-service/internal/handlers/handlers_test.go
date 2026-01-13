package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	generated "github.com/yourorg/user-service/internal/sqlc_generated"
	"go.uber.org/zap"
)

// Ensure mockQueries implements generated.Querier interface
var _ generated.Querier = (*mockQueries)(nil)

// mockLogger is a mock implementation of Logger
type mockLogger struct{}

func (m *mockLogger) Info(msg string, fields ...zap.Field)  {}
func (m *mockLogger) Error(msg string, fields ...zap.Field) {}
func (m *mockLogger) Fatal(msg string, fields ...zap.Field) {}

// mockQueries is a mock implementation of generated.Queries
type mockQueries struct {
	GetUsersFunc    func(ctx context.Context) ([]generated.GetUsersRow, error)
	GetUserByIDFunc func(ctx context.Context, id int32) (generated.GetUserByIDRow, error)
	CreateUserFunc  func(ctx context.Context, arg generated.CreateUserParams) (generated.CreateUserRow, error)
}

func (m *mockQueries) GetUsers(ctx context.Context) ([]generated.GetUsersRow, error) {
	if m.GetUsersFunc != nil {
		return m.GetUsersFunc(ctx)
	}
	return nil, nil
}

func (m *mockQueries) GetUserByID(ctx context.Context, id int32) (generated.GetUserByIDRow, error) {
	if m.GetUserByIDFunc != nil {
		return m.GetUserByIDFunc(ctx, id)
	}
	return generated.GetUserByIDRow{}, pgx.ErrNoRows
}

func (m *mockQueries) CreateUser(ctx context.Context, arg generated.CreateUserParams) (generated.CreateUserRow, error) {
	if m.CreateUserFunc != nil {
		return m.CreateUserFunc(ctx, arg)
	}
	return generated.CreateUserRow{}, nil
}

// setupTestHandler creates a test handler with mocked dependencies
func setupTestHandler(queries *mockQueries) (*Handler, *echo.Echo) {
	logger := &mockLogger{}
	handler := New(NewHandlerOptions{
		Logger:  logger,
		Queries: queries, // mockQueries implements Querier interface
	})

	e := echo.New()
	handler.RegisterRoutes(e)

	return handler, e
}

func TestHealth(t *testing.T) {
	_, e := setupTestHandler(&mockQueries{})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, "user-service", response["service"])
}

func TestGetUsers_Success(t *testing.T) {
	mockUsers := []generated.GetUsersRow{
		{ID: 1, Name: "John Doe", Email: "john@example.com"},
		{ID: 2, Name: "Jane Smith", Email: "jane@example.com"},
	}

	mockQueries := &mockQueries{
		GetUsersFunc: func(ctx context.Context) ([]generated.GetUsersRow, error) {
			return mockUsers, nil
		},
	}

	_, e := setupTestHandler(mockQueries)

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)

	users, ok := response["users"].([]interface{})
	require.True(t, ok)
	assert.Len(t, users, 2)

	user1 := users[0].(map[string]interface{})
	assert.Equal(t, float64(1), user1["id"])
	assert.Equal(t, "John Doe", user1["name"])
	assert.Equal(t, "john@example.com", user1["email"])
}

func TestGetUsers_Empty(t *testing.T) {
	mockQueries := &mockQueries{
		GetUsersFunc: func(ctx context.Context) ([]generated.GetUsersRow, error) {
			return []generated.GetUsersRow{}, nil
		},
	}

	_, e := setupTestHandler(mockQueries)

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)

	users := response["users"].([]interface{})
	assert.Len(t, users, 0)
}

func TestGetUsers_DatabaseError(t *testing.T) {
	mockQueries := &mockQueries{
		GetUsersFunc: func(ctx context.Context) ([]generated.GetUsersRow, error) {
			return nil, errors.New("connection refused")
		},
	}

	_, e := setupTestHandler(mockQueries)

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["error"], "unavailable")
}

func TestGetUserByID_Success(t *testing.T) {
	mockUser := generated.GetUserByIDRow{
		ID:    1,
		Name:  "John Doe",
		Email: "john@example.com",
	}

	mockQueries := &mockQueries{
		GetUserByIDFunc: func(ctx context.Context, id int32) (generated.GetUserByIDRow, error) {
			return mockUser, nil
		},
	}

	_, e := setupTestHandler(mockQueries)

	req := httptest.NewRequest(http.MethodGet, "/api/users/1", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, float64(1), response["id"])
	assert.Equal(t, "John Doe", response["name"])
	assert.Equal(t, "john@example.com", response["email"])
}

func TestGetUserByID_NotFound(t *testing.T) {
	mockQueries := &mockQueries{
		GetUserByIDFunc: func(ctx context.Context, id int32) (generated.GetUserByIDRow, error) {
			return generated.GetUserByIDRow{}, pgx.ErrNoRows
		},
	}

	_, e := setupTestHandler(mockQueries)

	req := httptest.NewRequest(http.MethodGet, "/api/users/999", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "User not found", response["error"])
}

func TestGetUserByID_InvalidID(t *testing.T) {
	_, e := setupTestHandler(&mockQueries{})

	req := httptest.NewRequest(http.MethodGet, "/api/users/invalid", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Invalid user ID", response["error"])
}

func TestCreateUser_Success(t *testing.T) {
	mockUser := generated.CreateUserRow{
		ID:    1,
		Name:  "John Doe",
		Email: "john@example.com",
	}

	mockQueries := &mockQueries{
		CreateUserFunc: func(ctx context.Context, arg generated.CreateUserParams) (generated.CreateUserRow, error) {
			return mockUser, nil
		},
	}

	_, e := setupTestHandler(mockQueries)

	requestBody := map[string]string{
		"name":  "John Doe",
		"email": "john@example.com",
	}
	body, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBuffer(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var response map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "User created successfully", response["message"])

	user := response["user"].(map[string]interface{})
	assert.Equal(t, float64(1), user["id"])
	assert.Equal(t, "John Doe", user["name"])
	assert.Equal(t, "john@example.com", user["email"])
}

func TestCreateUser_InvalidBody(t *testing.T) {
	_, e := setupTestHandler(&mockQueries{})

	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBufferString("invalid json"))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Invalid request body", response["error"])
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	mockQueries := &mockQueries{
		CreateUserFunc: func(ctx context.Context, arg generated.CreateUserParams) (generated.CreateUserRow, error) {
			return generated.CreateUserRow{}, errors.New("duplicate key value violates unique constraint")
		},
	}

	_, e := setupTestHandler(mockQueries)

	requestBody := map[string]string{
		"name":  "John Doe",
		"email": "existing@example.com",
	}
	body, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBuffer(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["error"], "already exists")
}

func TestCreateUser_DatabaseError(t *testing.T) {
	mockQueries := &mockQueries{
		CreateUserFunc: func(ctx context.Context, arg generated.CreateUserParams) (generated.CreateUserRow, error) {
			return generated.CreateUserRow{}, errors.New("connection refused")
		},
	}

	_, e := setupTestHandler(mockQueries)

	requestBody := map[string]string{
		"name":  "John Doe",
		"email": "john@example.com",
	}
	body, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBuffer(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["error"], "unavailable")
}
