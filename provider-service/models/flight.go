package models

type FlightResult struct {
    FlightID     string  `json:"flight_id"`
    Airline      string  `json:"airline"`
    Departure    string  `json:"departure"`
    Arrival      string  `json:"arrival"`
    Price        float64 `json:"price"`
    Duration     string  `json:"duration"`
    Availability bool    `json:"availability"`
}