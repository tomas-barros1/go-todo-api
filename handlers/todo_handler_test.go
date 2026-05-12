package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestCreateTodo(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	token, err := authToken(app, "joao", "123")
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{
		"description": "Estudar Go",
	})
	req, _ := http.NewRequest("POST", "/api/todos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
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

	todo := result["todo"].(map[string]interface{})
	if todo["description"] != "Estudar Go" {
		t.Errorf("expected 'Estudar Go', got %v", todo["description"])
	}
}

func TestCreateTodoUnauthorized(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{
		"description": "Estudar Go",
	})
	req, _ := http.NewRequest("POST", "/api/todos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, testTimeout)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestListTodos(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	token, err := authToken(app, "joao", "123")
	if err != nil {
		t.Fatal(err)
	}

	for _, desc := range []string{"Tarefa 1", "Tarefa 2"} {
		body, _ := json.Marshal(map[string]string{"description": desc})
		req, _ := http.NewRequest("POST", "/api/todos", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := app.Test(req, testTimeout)
		resp.Body.Close()
	}

	req, _ := http.NewRequest("GET", "/api/todos", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req, testTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	todos := result["todos"].([]interface{})
	if len(todos) != 2 {
		t.Errorf("expected 2 todos, got %d", len(todos))
	}
}

func TestListTodosOnlyOwnUser(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	token1, err := authToken(app, "joao", "123")
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{"description": "Tarefa do Joao"})
	req, _ := http.NewRequest("POST", "/api/todos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token1)
	resp, _ := app.Test(req, testTimeout)
	resp.Body.Close()

	token2, err := authToken(app, "maria", "123")
	if err != nil {
		t.Fatal(err)
	}

	req, _ = http.NewRequest("GET", "/api/todos", nil)
	req.Header.Set("Authorization", "Bearer "+token2)
	resp, err = app.Test(req, testTimeout)
	if err != nil {
		t.Fatal(err)
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	todos := result["todos"].([]interface{})
	if len(todos) != 0 {
		t.Errorf("expected 0 todos for maria, got %d", len(todos))
	}
}

func TestGetTodoById(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	token, err := authToken(app, "joao", "123")
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{"description": "Meu todo"})
	req, _ := http.NewRequest("POST", "/api/todos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req, testTimeout)

	var created map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	todoID := created["todo"].(map[string]interface{})["ID"]

	req, _ = http.NewRequest("GET", "/api/todos/"+toString(todoID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = app.Test(req, testTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestGetTodoNotFound(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	token, err := authToken(app, "joao", "123")
	if err != nil {
		t.Fatal(err)
	}

	req, _ := http.NewRequest("GET", "/api/todos/999", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req, testTimeout)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestUpdateTodo(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	token, err := authToken(app, "joao", "123")
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{"description": "Original"})
	req, _ := http.NewRequest("POST", "/api/todos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req, testTimeout)

	var created map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	todoID := created["todo"].(map[string]interface{})["ID"]

	updateBody, _ := json.Marshal(map[string]interface{}{
		"description": "Atualizado",
		"done":        true,
	})
	req, _ = http.NewRequest("PUT", "/api/todos/"+toString(todoID), bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = app.Test(req, testTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	updated := result["todo"].(map[string]interface{})
	if updated["description"] != "Atualizado" {
		t.Errorf("expected 'Atualizado', got %v", updated["description"])
	}
}

func TestDeleteTodo(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	token, err := authToken(app, "joao", "123")
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{"description": "Para deletar"})
	req, _ := http.NewRequest("POST", "/api/todos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req, testTimeout)

	var created map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	todoID := created["todo"].(map[string]interface{})["ID"]

	req, _ = http.NewRequest("DELETE", "/api/todos/"+toString(todoID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = app.Test(req, testTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	req, _ = http.NewRequest("GET", "/api/todos/"+toString(todoID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ = app.Test(req, testTimeout)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 after delete, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestOwnershipCannotAccessOtherUserTodo(t *testing.T) {
	app, _, err := setupTest()
	if err != nil {
		t.Fatal(err)
	}

	token1, err := authToken(app, "joao", "123")
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]string{"description": "Segredo do Joao"})
	req, _ := http.NewRequest("POST", "/api/todos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token1)
	resp, _ := app.Test(req, testTimeout)

	var created map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	todoID := created["todo"].(map[string]interface{})["ID"]

	token2, err := authToken(app, "maria", "123")
	if err != nil {
		t.Fatal(err)
	}

	req, _ = http.NewRequest("GET", "/api/todos/"+toString(todoID), nil)
	req.Header.Set("Authorization", "Bearer "+token2)
	resp, _ = app.Test(req, testTimeout)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 when accessing other user's todo, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	updateBody, _ := json.Marshal(map[string]string{"description": "Hackeado"})
	req, _ = http.NewRequest("PUT", "/api/todos/"+toString(todoID), bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token2)
	resp, _ = app.Test(req, testTimeout)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 when updating other user's todo, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	req, _ = http.NewRequest("DELETE", "/api/todos/"+toString(todoID), nil)
	req.Header.Set("Authorization", "Bearer "+token2)
	resp, _ = app.Test(req, testTimeout)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 when deleting other user's todo, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func toString(v interface{}) string {
	return fmt.Sprint(v)
}
