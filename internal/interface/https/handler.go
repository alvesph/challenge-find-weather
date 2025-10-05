package https

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/alvesph/challenge-find-climate/configs"
	"github.com/alvesph/challenge-find-climate/internal/infra/cep"
	"github.com/alvesph/challenge-find-climate/internal/infra/clima"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

func isValidCEP(cep string) bool {
	re := regexp.MustCompile(`^\d{8}$`)
	return re.MatchString(cep)
}

var rateLimiter = make(chan struct{}, 3)

func BuscarClimaHandler(w http.ResponseWriter, r *http.Request) {

	select {
	case rateLimiter <- struct{}{}:
		defer func() { <-rateLimiter }()
		cepValue := r.URL.Query().Get("cep")
		if !isValidCEP(cepValue) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(ErrorResponse{Message: "invalid zipcode"})
			return
		}

		endereco, err := cep.BuscarEnderecoPorCEP(cepValue)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ErrorResponse{Message: "can not find zipcode"})
			return
		}

		// Carrega config para pegar a chave da WeatherAPI
		cfg, _ := configs.LoadConfig(".")
		tempC, err := clima.BuscarTemperaturaPorCidade(cfg.WeatherAPIKey, endereco.Localidade, endereco.UF)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Message: "can not get weather"})
			return
		}

		tempF := tempC*1.8 + 32
		tempK := tempC + 273

		resp := map[string]float64{
			"temp_C": tempC,
			"temp_F": tempF,
			"temp_K": tempK,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	default:
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "rate limit exceeded"})
		return
	}
}
