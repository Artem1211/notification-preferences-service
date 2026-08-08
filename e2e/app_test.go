package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"notification-preferences-service/internal/app"
	"notification-preferences-service/internal/db"
	"notification-preferences-service/internal/testutil"
)

const apiKey = "test-secret"

var server *httptest.Server

func TestMain(m *testing.M) {
	dsn, teardown := testutil.StartPostgres("../migrations", "e2e_test")

	conn, err := db.Connect(dsn)
	if err != nil {
		panic(err)
	}

	router, err := app.NewRouter(conn, apiKey)
	if err != nil {
		panic(err)
	}
	server = httptest.NewServer(router)

	code := m.Run()

	server.Close()
	conn.Close()
	teardown()
	os.Exit(code)
}

func doRequest(t *testing.T, method, path string, body interface{}, withAuth bool) *http.Response {
	t.Helper()

	var reader *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}

	req, err := http.NewRequestWithContext(context.Background(), method, server.URL+path, reader)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if withAuth {
		req.Header.Set("x-api-key", apiKey)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func decodeJSON(t *testing.T, resp *http.Response, target interface{}) {
	t.Helper()
	require.NoError(t, json.NewDecoder(resp.Body).Decode(target))
}

func TestHealth_IsPublic(t *testing.T) {
	resp := doRequest(t, http.MethodGet, "/health", nil, false)
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestProtectedEndpoint_RejectsWithoutAPIKey(t *testing.T) {
	resp := doRequest(t, http.MethodGet, "/users/"+uuid.NewString()+"/preferences", nil, false)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestGetPreferences_ReturnsSeededDefaults(t *testing.T) {
	resp := doRequest(t, http.MethodGet, "/users/"+uuid.NewString()+"/preferences", nil, true)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Preferences []map[string]interface{} `json:"preferences"`
	}
	decodeJSON(t, resp, &body)
	require.Len(t, body.Preferences, 6)
}

func TestPreferenceLifecycle_UpsertThenDelete(t *testing.T) {
	userID := uuid.NewString()

	upsertResp := doRequest(t, http.MethodPost, "/users/"+userID+"/preferences", map[string]interface{}{
		"notificationType": "marketing_email",
		"channel":          "email",
		"enabled":          true,
	}, true)
	require.Equal(t, http.StatusCreated, upsertResp.StatusCode)

	deleteResp := doRequest(t, http.MethodDelete, "/users/"+userID+"/preferences/marketing_email/email", nil, true)
	require.Equal(t, http.StatusNoContent, deleteResp.StatusCode)

	notFoundResp := doRequest(t, http.MethodDelete, "/users/"+userID+"/preferences/marketing_email/email", nil, true)
	require.Equal(t, http.StatusNotFound, notFoundResp.StatusCode)
}

func TestQuietHoursLifecycle_UpsertThenDelete(t *testing.T) {
	userID := uuid.NewString()

	putResp := doRequest(t, http.MethodPut, "/users/"+userID+"/quiet-hours", map[string]interface{}{
		"start":    "22:00",
		"end":      "08:00",
		"timezone": "Europe/Kyiv",
	}, true)
	require.Equal(t, http.StatusOK, putResp.StatusCode)

	deleteResp := doRequest(t, http.MethodDelete, "/users/"+userID+"/quiet-hours", nil, true)
	require.Equal(t, http.StatusNoContent, deleteResp.StatusCode)

	notFoundResp := doRequest(t, http.MethodDelete, "/users/"+userID+"/quiet-hours", nil, true)
	require.Equal(t, http.StatusNotFound, notFoundResp.StatusCode)
}

func TestPolicyLifecycle_UpsertThenList(t *testing.T) {
	region := uuid.NewString()

	upsertResp := doRequest(t, http.MethodPost, "/policies", map[string]interface{}{
		"notificationType": "marketing_sms",
		"channel":          "sms",
		"region":           region,
		"enabled":          false,
	}, true)
	require.Equal(t, http.StatusCreated, upsertResp.StatusCode)

	listResp := doRequest(t, http.MethodGet, "/policies?limit=100&offset=0", nil, true)
	require.Equal(t, http.StatusOK, listResp.StatusCode)

	var list struct {
		Total int64 `json:"total"`
	}
	decodeJSON(t, listResp, &list)
	require.GreaterOrEqual(t, list.Total, int64(1))
}

func TestEvaluate_DeniesWhenBlockedByGlobalPolicy(t *testing.T) {
	region := uuid.NewString()

	policyResp := doRequest(t, http.MethodPost, "/policies", map[string]interface{}{
		"notificationType": "marketing_email",
		"channel":          "email",
		"region":           region,
		"enabled":          false,
	}, true)
	require.Equal(t, http.StatusCreated, policyResp.StatusCode)

	evalResp := doRequest(t, http.MethodPost, "/evaluate", map[string]interface{}{
		"userId":           uuid.NewString(),
		"notificationType": "marketing_email",
		"channel":          "email",
		"region":           region,
		"datetime":         "2026-05-21T21:30:00Z",
	}, true)
	require.Equal(t, http.StatusOK, evalResp.StatusCode)

	var result struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	decodeJSON(t, evalResp, &result)
	require.Equal(t, "deny", result.Decision)
	require.Equal(t, "blocked_by_global_policy", result.Reason)
}

func TestEvaluate_AllowsTransactionalByDefault(t *testing.T) {
	evalResp := doRequest(t, http.MethodPost, "/evaluate", map[string]interface{}{
		"userId":           uuid.NewString(),
		"notificationType": "transactional_email",
		"channel":          "email",
		"region":           uuid.NewString(),
		"datetime":         "2026-05-21T21:30:00Z",
	}, true)
	require.Equal(t, http.StatusOK, evalResp.StatusCode)

	var result struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	decodeJSON(t, evalResp, &result)
	require.Equal(t, "allow", result.Decision)
	require.Equal(t, "default_allowed", result.Reason)
}

func TestEvaluate_RejectsInvalidTypeChannelPair(t *testing.T) {
	evalResp := doRequest(t, http.MethodPost, "/evaluate", map[string]interface{}{
		"userId":           uuid.NewString(),
		"notificationType": "transactional_email",
		"channel":          "sms",
		"region":           uuid.NewString(),
		"datetime":         "2026-05-21T21:30:00Z",
	}, true)
	require.Equal(t, http.StatusBadRequest, evalResp.StatusCode)
}
