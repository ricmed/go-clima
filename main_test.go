package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.GET("/clima/:cep", getClima)
	return r
}

func TestIsValidCEP(t *testing.T) {
	tests := []struct {
		name     string
		cep      string
		expected bool
	}{
		{"CEP válido com 8 dígitos", "12345678", true},
		{"CEP válido com hífen", "12345-678", true},
		{"CEP válido com espaços", "12345 678", true},
		{"CEP inválido com menos dígitos", "1234567", false},
		{"CEP inválido com mais dígitos", "123456789", false},
		{"CEP vazio", "", false},
		{"CEP com letras", "12345abc", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidCEP(tt.cep)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCelsiusToFahrenheit(t *testing.T) {
	tests := []struct {
		celsius    float64
		fahrenheit float64
	}{
		{0, 32},
		{100, 212},
		{37, 98.6},
		{-40, -40},
	}

	for _, tt := range tests {
		result := celsiusToFahrenheit(tt.celsius)
		assert.InDelta(t, tt.fahrenheit, result, 0.1)
	}
}

func TestCelsiusToKelvin(t *testing.T) {
	tests := []struct {
		celsius float64
		kelvin  float64
	}{
		{0, 273},
		{100, 373},
		{37, 310},
		{-273, 0},
	}

	for _, tt := range tests {
		result := celsiusToKelvin(tt.celsius)
		assert.InDelta(t, tt.kelvin, result, 0.1)
	}
}

func TestGetClimaInvalidCEP(t *testing.T) {
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/clima/123", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

	var response ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "invalid zipcode", response.Message)
}

func TestGetClimaValidFormat(t *testing.T) {
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/clima/12345678", nil)
	router.ServeHTTP(w, req)

	// Como não temos mock da API externa, esperamos um erro 404 ou 500
	assert.True(t, w.Code == http.StatusNotFound || w.Code == http.StatusInternalServerError)
}

func TestGetClimaWithHyphen(t *testing.T) {
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/clima/12345-678", nil)
	router.ServeHTTP(w, req)

	// Como não temos mock da API externa, esperamos um erro 404 ou 500
	assert.True(t, w.Code == http.StatusNotFound || w.Code == http.StatusInternalServerError)
}

func TestRegexCEP(t *testing.T) {
	cep := "12345-678"
	cleaned := regexp.MustCompile(`[^\d]`).ReplaceAllString(cep, "")
	assert.Equal(t, "12345678", cleaned)

	cep2 := "12345 678"
	cleaned2 := regexp.MustCompile(`[^\d]`).ReplaceAllString(cep2, "")
	assert.Equal(t, "12345678", cleaned2)
}
