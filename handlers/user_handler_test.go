package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestRegisterUser(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{
		"username": "joao",
		"password": "123456",
	})
	req, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, testTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected 201, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	if result["token"] == nil {
		t.Error("expected token in response")
	}
}

func TestRegisterDuplicateUser(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{
		"username": "joao",
		"password": "123456",
	})

	req1, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewReader(body))
	req1.Header.Set("Content-Type", "application/json")
	resp1, _ := app.Test(req1, testTimeout)
	resp1.Body.Close()

	req2, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	resp2, _ := app.Test(req2, testTimeout)
	if resp2.StatusCode != http.StatusConflict {
		t.Errorf("expected 409 for duplicate, got %d", resp2.StatusCode)
	}
	resp2.Body.Close()
}

func TestLoginSuccess(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	registerBody, _ := json.Marshal(map[string]string{
		"username": "joao",
		"password": "123456",
	})
	reqReg, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewReader(registerBody))
	reqReg.Header.Set("Content-Type", "application/json")
	respReg, _ := app.Test(reqReg, testTimeout)
	respReg.Body.Close()

	loginBody, _ := json.Marshal(map[string]string{
		"username": "joao",
		"password": "123456",
	})
	reqLogin, _ := http.NewRequest("POST", "/api/auth/login", bytes.NewReader(loginBody))
	reqLogin.Header.Set("Content-Type", "application/json")
	respLogin, err := app.Test(reqLogin, testTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if respLogin.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", respLogin.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(respLogin.Body).Decode(&result)
	respLogin.Body.Close()

	if result["token"] == nil {
		t.Error("expected token on login")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{
		"username": "joao",
		"password": "wrongpass",
	})
	req, _ := http.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, testTimeout)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}
