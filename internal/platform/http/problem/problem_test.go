package problem_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

func TestWrite_SetsProblemContentTypeAndRequestID(t *testing.T) {
	t.Parallel()

	var captured problem.Problem
	handler := middleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		problem.Write(w, r, problem.InternalError())
	}))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", nil)
	req.Header.Set(middleware.RequestIDHeader, "req-test-123")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Equal(t, problem.ContentType, rec.Header().Get("Content-Type"))

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &captured))
	assert.Equal(t, "urn:qalaim:errors:internal-error", captured.Type)
	assert.Equal(t, "Internal Server Error", captured.Title)
	assert.Equal(t, http.StatusInternalServerError, captured.Status)
	assert.Equal(t, problem.CodeInternalError, captured.Code)
	assert.Equal(t, "req-test-123", captured.RequestID)
}

func TestProblemConstructors(t *testing.T) {
	t.Parallel()

	assert.Equal(t, http.StatusBadRequest, problem.BadRequest("bad").Status)
	assert.Equal(t, problem.CodeInvalidRequest, problem.BadRequest("bad").Code)

	assert.Equal(t, http.StatusUnprocessableEntity, problem.ValidationFailed("invalid").Status)
	assert.Equal(t, problem.CodeValidationFailed, problem.ValidationFailed("invalid").Code)

	assert.Equal(t, http.StatusNotFound, problem.NotFound("missing").Status)
	assert.Equal(t, problem.CodeNotFound, problem.NotFound("missing").Code)

	assert.Equal(t, http.StatusMethodNotAllowed, problem.MethodNotAllowed("nope").Status)
	assert.Equal(t, problem.CodeMethodNotAllowed, problem.MethodNotAllowed("nope").Code)

	assert.Equal(t, http.StatusUnsupportedMediaType, problem.UnsupportedMediaType("xml").Status)
	assert.Equal(t, problem.CodeUnsupportedMediaType, problem.UnsupportedMediaType("xml").Code)

	assert.Equal(t, http.StatusServiceUnavailable, problem.ServiceUnavailable("down").Status)
	assert.Equal(t, problem.CodeServiceUnavailable, problem.ServiceUnavailable("down").Code)
}
