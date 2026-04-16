package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetRate_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/convert", r.URL.Path)
		assert.Equal(t, "USD", r.URL.Query().Get("from"))
		assert.Equal(t, "EUR", r.URL.Query().Get("to"))

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(RateResponse{
			Base:   "USD",
			Target: "EUR",
			Rate:   0.9,
		})
	}))
	defer server.Close()

	service := NewExchangeService(server.URL)

	rate, err := service.GetRate("USD", "EUR")

	assert.NoError(t, err)
	assert.Equal(t, 0.9, rate)
}

func TestGetRate_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(RateResponse{
			ErrorMsg: "invalid currency pair",
		})
	}))
	defer server.Close()

	service := NewExchangeService(server.URL)

	_, err := service.GetRate("AAA", "BBB")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid currency pair")
}

func TestGetRate_BadJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("this is not json"))
	}))
	defer server.Close()

	service := NewExchangeService(server.URL)

	_, err := service.GetRate("USD", "EUR")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "decode error")
}
