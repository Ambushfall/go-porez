package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleJSONRequestParams(t *testing.T) {
	var upitStanja UpitStanja
	mcPostBody := map[string]interface{}{
		"email":    "lukathetormentor@gmail.com",
		"password": "Colafireman1!",
	}
	body, _ := json.Marshal(mcPostBody)
	request := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	response := httptest.NewRecorder()
	HandleJSONRequestParams(response, request)
	res := response.Result()
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	parseJSONString(string(data), &upitStanja)
	if err != nil {
		t.Errorf("expected error to be nil got %v", err)
	}
	t.Run("returns Pepper's score", func(t *testing.T) {

		got := upitStanja.IsObveznik
		want := true

		if got != want {
			t.Errorf("got %t, want %t", got, want)
		}
	})

}
