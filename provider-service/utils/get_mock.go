package utils

import (
	// ...existing import...
	"encoding/json"
	"io/ioutil"
)

// Struct sesuai sample.json
type FlightMock struct {
	ID            string  `json:"id"`
	Airline       string  `json:"airline"`
	FlightNumber  string  `json:"flight_number"`
	From          string  `json:"from"`
	To            string  `json:"to"`
	DepartureTime string  `json:"departure_time"`
	ArrivalTime   string  `json:"arrival_time"`
	Price         float64 `json:"price"`
	Currency      string  `json:"currency"`
	Available     bool    `json:"available"`
}

func LoadMockFlights(path string) ([]FlightMock, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var flights []FlightMock
	err = json.Unmarshal(data, &flights)
	return flights, err
}
