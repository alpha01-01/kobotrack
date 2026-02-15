package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func postJSON(url string, body interface{}, headers map[string]string) ([]byte, error) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func get(url, token string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func main() {
	base := "http://localhost:8080"
	// Wait a moment for server
	time.Sleep(2 * time.Second)
	// Login
	creds := map[string]string{"email": "admin@kobotrack.com", "password": "Admin123!"}
	b, err := postJSON(base+"/api/auth/login", creds, nil)
	if err != nil {
		fmt.Println("LOGIN_ERROR:", err)
		os.Exit(1)
	}
	var loginResp map[string]interface{}
	if err := json.Unmarshal(b, &loginResp); err != nil {
		fmt.Println("LOGIN_PARSE_ERROR:", err)
		os.Exit(1)
	}
	// token may be at .token
	token, _ := loginResp["token"].(string)
	fmt.Println("TOKEN:", token)

	endpoints := []string{
		"/api/reports/collection-rate?term=2025",
		"/api/reports/payments?start_date=2020-01-01&end_date=2026-02-07",
		"/api/reports/outstanding-balances",
		"/api/reports/reconciliation-summary?start_date=2020-01-01&end_date=2026-02-07",
	}

	for _, ep := range endpoints {
		fmt.Println("---", ep)
		resp, err := get(base+ep, token)
		if err != nil {
			fmt.Println("ERR:", err)
			continue
		}
		fmt.Println(string(resp))
	}
}
