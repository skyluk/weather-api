package weather

import (
	"github.com/skyluk/forecast-api/internal/models"
)

// WeatherAdapter interface specification.
//
//mockery:generate: true
//mockery:structname: MockWeatherAdapter
type WeatherAdapter interface {
	GetForecast(models.Point) (*models.SimpleForecast, error)
}
