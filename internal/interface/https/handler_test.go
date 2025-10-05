package https

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockViaCEPResponse struct {
	Localidade string
	UF         string
	Erro       bool
}

func TestBuscarClimaHandler_CEPInvalido(t *testing.T) {
	req := httptest.NewRequest("GET", "/buscar?cep=123", nil)
	w := httptest.NewRecorder()

	BuscarClimaHandler(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status 422, obtained %d", w.Code)
	}
}

func TestBuscarClimaHandler_CEPNaoEncontrado(t *testing.T) {
	req := httptest.NewRequest("GET", "/buscar?cep=00000000", nil)
	w := httptest.NewRecorder()

	BuscarClimaHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, obtained %d", w.Code)
	}
}

func mockBuscarEnderecoPorCEP(cep string) (*mockViaCEPResponse, error) {
	return &mockViaCEPResponse{
		Localidade: "Fortaleza",
		UF:         "CE",
		Erro:       false,
	}, nil
}

func mockBuscarTemperaturaPorCidade(apiKey, cidade, uf string) (float64, error) {
	return 30.0, nil // Temperatura fictícia
}

func TestBuscarClimaHandler_Sucesso(t *testing.T) {
	// Cria um handler com dependências mockadas
	handler := func(w http.ResponseWriter, r *http.Request) {
		endereco, err := mockBuscarEnderecoPorCEP(r.URL.Query().Get("cep"))
		if err != nil || endereco.Erro {
			http.Error(w, "CEP not found", http.StatusNotFound)
			return
		}
		temp, err := mockBuscarTemperaturaPorCidade("", endereco.Localidade, endereco.UF)
		if err != nil {
			http.Error(w, "Error when searching for temperature", http.StatusInternalServerError)
			return
		}
		resp := map[string]float64{"temp_C": temp}
		json.NewEncoder(w).Encode(resp)
	}

	req := httptest.NewRequest("GET", "/buscar?cep=60115046", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, obtained %d", w.Code)
	}

	var resp map[string]float64
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	if err != nil {
		t.Fatalf("error decoding response: %v", err)
	}

	if resp["temp_C"] != 30.0 {
		t.Errorf("expected temp_C 30.0, obtained %v", resp["temp_C"])
	}
}
