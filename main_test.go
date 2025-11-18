package main

import (
	"fmt"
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
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	testCase := []struct {
		transmitValue int
		expectedValue int
	}{
		{transmitValue: 0, expectedValue: 0},
		{transmitValue: 1, expectedValue: 1},
		{transmitValue: 2, expectedValue: 2},
		{transmitValue: 100, expectedValue: 100},
	}

	for _, v := range testCase {
		url := fmt.Sprintf("/cafe?city=%v&count=%v", city, v.transmitValue)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		body := strings.TrimSpace(response.Body.String())
		cafes := strings.Split(body, ",")

		var nonEmptyCafes []string

		for _, v := range cafes {
			if v != "" {
				nonEmptyCafes = append(nonEmptyCafes, v)
			}
		}

		expected := min(v.expectedValue, len(cafeList[city]))

		require.Equal(t, http.StatusOK, response.Code, "запрос должен возвращать 200 OK")
		assert.Equal(t, expected, len(nonEmptyCafes))
	}

}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	testCase := []struct {
		searchPattern string
		expectedCount int
	}{
		{searchPattern: "фасоль", expectedCount: 0},
		{searchPattern: "кофе", expectedCount: 2},
		{searchPattern: "вилка", expectedCount: 1},
	}

	for _, v := range testCase {

		url := fmt.Sprintf("/cafe?city=%v&search=%v", city, v.searchPattern)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code, "запрос должен возвращать 200 OK")

		body := strings.TrimSpace(response.Body.String())
		splitBody := strings.Split(body, ",")

		var nonEmptyValues []string

		for _, v := range splitBody {
			if v != "" {
				nonEmptyValues = append(nonEmptyValues, v)
			}
		}

		assert.Equal(t, v.expectedCount, len(nonEmptyValues))

		lowerSearch := strings.ToLower(v.searchPattern)

		for _, cafe := range nonEmptyValues {
			assert.True(t, strings.Contains(strings.ToLower(cafe), lowerSearch),
				"кафе %q не содержит подстроку %q", cafe, v.searchPattern)
		}

	}

}
