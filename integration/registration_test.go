//go:build integration

package integration_test

import (
	"CA_Portal_backend/database"
	"CA_Portal_backend/router"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func TestRegistrationLifecycle(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri != "mongodb://127.0.0.1:27028" {
		t.Fatal("Start the disposable test MongoDB on 127.0.0.1:27028 and set TEST_MONGO_URI=mongodb://127.0.0.1:27028")
	}
	t.Setenv("MONGO_URI", uri)
	t.Setenv("MONGO_DB_NAME", fmt.Sprintf("ca_integration_%d", time.Now().UnixNano()))
	t.Setenv("JWT_SECRET", "local-integration-secret-not-for-deployment")
	t.Setenv("ADMIN_USERNAMES", "")
	t.Setenv("CORS_ORIGINS", "http://localhost:3000")
	db, err := database.Connect()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Drop(context.Background()); err != nil {
			t.Error(err)
		}
		if err := database.Disconnect(); err != nil {
			t.Error(err)
		}
	})
	app := router.NewApp()
	call := func(method, path string, body any, token string, want int) map[string]any {
		t.Helper()
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(encoded))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := app.Test(req, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var result map[string]any
		if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			t.Fatalf("%s %s: wanted %d, got %d: %v", method, path, want, res.StatusCode, result)
		}
		return result
	}
	payload := func(username, phone string) map[string]any {
		return map[string]any{
			"name": "Local Test", "username": username, "email": username + "@example.test",
			"password": "LocalTestPass1!", "phoneNumber": phone, "whatsappNumber": phone,
			"institute": "Test College", "year": 2, "were_ca": true,
			"why_choose_you": "I organize campus events.",
		}
	}
	call("GET", "/health", nil, "", 200)
	preflight := httptest.NewRequest("OPTIONS", "/api/user/register", nil)
	preflight.Header.Set("Origin", "http://localhost:3000")
	preflight.Header.Set("Access-Control-Request-Method", "POST")
	preflight.Header.Set("Access-Control-Request-Headers", "Content-Type")
	res, err := app.Test(preflight)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 204 || res.Header.Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Fatal("registration CORS preflight failed")
	}
	preflight.Header.Set("Origin", "https://unapproved.example")
	res, err = app.Test(preflight)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unapproved CORS origin was allowed")
	}

	for _, field := range []string{"username", "email", "phoneNumber", "whatsappNumber"} {
		p := payload("invalid", "9000000000")
		p[field] = "invalid value"
		call("POST", "/api/user/register", p, "", 400)
	}
	longPassword := payload("longpassword", "9000000000")
	longPassword["password"] = strings.Repeat("A", 73) + "a1!"
	call("POST", "/api/user/register", longPassword, "", 400)
	t.Run("missing secret never creates an account", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "")
		call("POST", "/api/user/register", payload("missingsecret", "9000000000"), "", 503)
		count, err := db.Collection("users").CountDocuments(context.Background(), bson.M{})
		if err != nil || count != 0 {
			t.Fatalf("unexpected account persisted: count=%d err=%v", count, err)
		}
	})
	created := call("POST", "/api/user/register", payload("firstuser", "9000000001"), "", 201)
	token := created["token"].(string)
	user := created["user"].(map[string]any)
	if _, leaked := user["password"]; leaked {
		t.Fatal("password returned")
	}
	if user["ca_id"] == "" || user["referral_code"] == "" || user["were_ca"] != true {
		t.Fatal("registration profile incomplete")
	}
	call("GET", "/api/user/profile", nil, token, 200)
	call("GET", "/api/user/profile", nil, "", 401)
	for _, method := range []string{"POST", "PATCH"} {
		call(method, "/api/user/login", map[string]any{"username": "FIRSTUSER", "password": "LocalTestPass1!"}, "", 200)
	}
	call("POST", "/api/user/login", map[string]any{"username": "firstuser@example.test", "password": "LocalTestPass1!"}, "", 200)
	call("POST", "/api/user/login", map[string]any{"username": "firstuser", "password": "incorrect"}, "", 401)
	call("POST", "/api/user/register", payload("firstuser", "9000000002"), "", 400)
	duplicateEmail := payload("duplicateemail", "9000000002")
	duplicateEmail["email"] = "firstuser@example.test"
	call("POST", "/api/user/register", duplicateEmail, "", 400)
	call("POST", "/api/user/register", payload("duplicatephone", "9000000001"), "", 400)

	referral := payload("referreduser", "9000000002")
	referral["referral_code"] = user["referral_code"]
	call("POST", "/api/user/register", referral, "", 201)
	profile := call("GET", "/api/user/profile", nil, token, 200)["user"].(map[string]any)
	if profile["referral_count"] != float64(1) {
		t.Fatal("referral count was not updated")
	}
	invalidReferral := payload("badreferral", "9000000003")
	invalidReferral["referral_code"] = "invalid_ca_MISSING"
	call("POST", "/api/user/register", invalidReferral, "", 400)
	count, err := db.Collection("users").CountDocuments(context.Background(), bson.M{"username": "badreferral"})
	if err != nil || count != 0 {
		t.Fatal("invalid referral created an account")
	}

	adminRoutes := []struct{ method, path string }{
		{"POST", "/api/tasks/create"}, {"POST", "/api/tasks/update/abc"}, {"DELETE", "/api/tasks/task/abc"},
		{"GET", "/api/submissions/all"}, {"GET", "/api/submissions/verify/abc"}, {"POST", "/api/submissions/comment/abc"},
	}
	for _, route := range adminRoutes {
		call(route.method, route.path, nil, "", 401)
		call(route.method, route.path, nil, token, 403)
	}
	t.Run("configured organizer can create a task", func(t *testing.T) {
		t.Setenv("ADMIN_USERNAMES", "firstuser")
		call("POST", "/api/tasks/create", map[string]any{"title": "Test task", "points": 10}, token, 201)
	})
	updated := call("PATCH", "/api/user/update", map[string]any{
		"name": "Updated Name", "points": 9999, "password": "replacement", "email": "changed@example.test",
	}, token, 200)["user"].(map[string]any)
	if updated["name"] != "Updated Name" || updated["points"] != float64(0) || updated["email"] != "firstuser@example.test" {
		t.Fatal("profile update changed protected account fields")
	}
	call("POST", "/api/user/login", map[string]any{"username": "firstuser", "password": "LocalTestPass1!"}, "", 200)
	call("PATCH", "/api/user/update", map[string]any{"username": "referreduser"}, token, 403)
	call("PATCH", "/api/user/setReferral", nil, "", 401)
	call("PATCH", "/api/user/setReferral", map[string]any{"username": "referreduser", "referral_code": user["referral_code"]}, token, 403)

	// Verify MongoDB itself enforces uniqueness, independently of HTTP prechecks.
	_, err = db.Collection("users").InsertOne(context.Background(), bson.M{
		"username": "firstuser", "email": "different@example.test", "phoneNumber": "9000000009",
	})
	if err == nil {
		t.Fatal("database accepted a duplicate username")
	}
}
