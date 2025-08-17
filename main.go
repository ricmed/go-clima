package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

type ViaCEPResponse struct {
	CEP         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	UF          string `json:"uf"`
	IBGE        string `json:"ibge"`
	GIA         string `json:"gia"`
	DDD         string `json:"ddd"`
	SIAFI       string `json:"siafi"`
	Erro        bool   `json:"erro"`
}

type WeatherResponse struct {
	Location struct {
		Name string `json:"name"`
	} `json:"location"`
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

type TemperatureResponse struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/clima/:cep", getClima)

	port := getEnv("PORT", "8080")
	fmt.Printf("Servidor rodando na porta %s\n", port)
	r.Run(":" + port)
}

func getClima(c *gin.Context) {
	cep := c.Param("cep")

	// Validar formato do CEP
	if !isValidCEP(cep) {
		c.JSON(http.StatusUnprocessableEntity, ErrorResponse{
			Message: "invalid zipcode",
		})
		return
	}

	// Buscar localização pelo CEP
	localidade, err := buscarLocalidade(cep)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Message: "can not find zipcode",
		})
		return
	}

	// Buscar temperatura pela localidade
	temperatura, err := buscarTemperatura(localidade)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "error fetching weather data",
		})
		return
	}

	// Converter temperaturas
	response := TemperatureResponse{
		TempC: temperatura,
		TempF: celsiusToFahrenheit(temperatura),
		TempK: celsiusToKelvin(temperatura),
	}

	c.JSON(http.StatusOK, response)
}

func isValidCEP(cep string) bool {
	// Remove caracteres não numéricos
	cep = regexp.MustCompile(`[^\d]`).ReplaceAllString(cep, "")

	// Verifica se tem exatamente 8 dígitos
	return len(cep) == 8
}

func buscarLocalidade(cep string) (string, error) {
	// Remove caracteres não numéricos
	cep = regexp.MustCompile(`[^\d]`).ReplaceAllString(cep, "")

	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var viaCEPResp ViaCEPResponse
	if err := json.Unmarshal(body, &viaCEPResp); err != nil {
		return "", err
	}

	if viaCEPResp.Erro {
		return "", fmt.Errorf("CEP não encontrado")
	}

	if viaCEPResp.Localidade == "" {
		return "", fmt.Errorf("localidade não encontrada")
	}

	return viaCEPResp.Localidade, nil
}

func buscarTemperatura(localidade string) (float64, error) {
	apiKey := getEnv("WEATHER_API_KEY", "sua_chave_aqui")
	url := fmt.Sprintf("http://api.weatherapi.com/v1/current.json?key=%s&q=%s&aqi=no",
		apiKey, localidade)

	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	var weatherResp WeatherResponse
	if err := json.Unmarshal(body, &weatherResp); err != nil {
		return 0, err
	}

	return weatherResp.Current.TempC, nil
}

func celsiusToFahrenheit(celsius float64) float64 {
	return celsius*1.8 + 32
}

func celsiusToKelvin(celsius float64) float64 {
	return celsius + 273
}

func getEnv(key, defaultValue string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return defaultValue
}
