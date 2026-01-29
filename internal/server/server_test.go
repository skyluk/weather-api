package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/skyluk/forecast-api/internal/adapters/weather"
	"github.com/skyluk/forecast-api/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandleForecastRequest(t *testing.T) {
	type testcase struct {
		name           string
		coordinate     string
		shouldErr      bool
		mockForecast   *models.SimpleForecast
		mockErr        error
		expectedStatus int
		expectedBody   string
	}

	testcases := []testcase{
		{
			name:       "successful forecast request",
			coordinate: "40.0,-150.0",
			mockForecast: &models.SimpleForecast{
				Forecast:    "Sunny",
				TempSummary: "warm",
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "Today's forecast is Sunny with warm temps.",
		},
		{
			name:           "missing coordinates",
			coordinate:     "",
			shouldErr:      true,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid coordinate request parameter",
		},

		{
			name:           "invalid coordinate format",
			coordinate:     "invalid",
			shouldErr:      true,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid coordinate request parameter",
		},
		{
			name:           "invalid latitude value",
			coordinate:     "abc,100.0",
			shouldErr:      true,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid value for latitude",
		},
		{
			name:           "invalid longitude value",
			coordinate:     "40.0,abc",
			shouldErr:      true,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid value for longitude",
		},
		{
			name:           "weather adapter error",
			coordinate:     "40.0,-150.0",
			shouldErr:      true,
			mockErr:        fmt.Errorf("forecast service unavailable"),
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "forecast service unavailable",
		},
	}

	for _, tcase := range testcases {
		t.Run(tcase.name, func(t *testing.T) {
			mockAdapter := new(weather.MockWeatherAdapter)

			// Only setup mock expectations if we're not testing coordinate parsing errors
			if !tcase.shouldErr || tcase.mockErr != nil {
				mockAdapter.On("GetForecast", mock.MatchedBy(func(p models.Point) bool {
					return p.Latitude == 40.0 && p.Longitude == -150.0
				})).Return(tcase.mockForecast, tcase.mockErr)
			}

			server, _ := NewApiServer(mockAdapter)

			req := httptest.NewRequest("GET", "/api/v1/forecast/"+tcase.coordinate, nil)
			w := httptest.NewRecorder()

			params := httprouter.Params{
				{
					Key:   "coordinate",
					Value: tcase.coordinate,
				},
			}

			server.HandleForecastRequest(w, req, params)

			assert.Equal(t, tcase.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tcase.expectedBody)
		})
	}
}
