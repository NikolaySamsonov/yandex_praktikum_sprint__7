package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}

	for _, tc := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, tc.request, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, tc.status, response.Code)
		assert.Equal(t, tc.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}

	for _, url := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(100, len(cafeList[city]))},
	}

	for _, tc := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			http.MethodGet,
			"/cafe?city="+city+"&count="+itoa(tc.count),
			nil,
		)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())

		got := 0
		if body != "" {
			got = len(strings.Split(body, ","))
		}

		assert.Equal(t, tc.want, got)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tc := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			http.MethodGet,
			"/cafe?city="+city+"&search="+tc.search,
			nil,
		)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())

		var cafes []string
		if body != "" {
			cafes = strings.Split(body, ",")
		}

		assert.Equal(t, tc.wantCount, len(cafes))

		needle := strings.ToLower(tc.search)
		for _, name := range cafes {
			assert.True(
				t,
				strings.Contains(strings.ToLower(name), needle),
				"cafe %q should contain %q",
				name, tc.search,
			)
		}
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var b [32]byte
	n := len(b)
	for i > 0 {
		n--
		b[n] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		n--
		b[n] = '-'
	}
	return string(b[n:])
}
