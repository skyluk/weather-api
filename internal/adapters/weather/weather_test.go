package weather

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"

	"github.com/skyluk/forecast-api/internal/models"
)

const LOCALHOST = "http://localhost"

func TestWeatherAdapter_getPointDetails_WithHelper(t *testing.T) {
	httpmock.Activate(t)
	defer httpmock.DeactivateAndReset()

	type testcase struct {
		name        string
		shouldErr   bool
		expectedErr error
		latitude    float32
		longitude   float32
		respBody    string
		respStatus  int
	}

	var testcases []testcase = []testcase{
		{
			name:       "successful point response",
			latitude:   40.0,
			longitude:  -150.0,
			respStatus: 200,
			respBody: `{
	 			"id": "http://localhost/points/40.000000,-150.000000",
	 			"properties": {
	   				"forecast": "http://localhost/gridpoints/BOU/35,45/forecast"
	 			}
	 		}`,
		},
		{
			name:        "failed point response",
			shouldErr:   true,
			expectedErr: fmt.Errorf("Error requesting lat/lon details: Unable to provide data for requested point 1,1"),
			latitude:    1.0,
			longitude:   1.0,
			respStatus:  404,
			respBody: `{
    			"correlationId": "12345678",
    			"title": "Data Unavailable For Requested Point",
    			"type": "https://api.weather.gov/problems/InvalidPoint",
    			"status": 404,
    			"detail": "Unable to provide data for requested point 1,1",
    			"instance": "https://api.weather.gov/requests/12345678"
			}`,
		},
	}

	for _, tcase := range testcases {
		t.Run(tcase.name, func(t *testing.T) {
			httpmock.Reset()

			// register mock responder for expected response
			httpmock.RegisterResponder(
				"GET",
				fmt.Sprintf(pointPath, tcase.latitude, tcase.longitude),
				httpmock.NewStringResponder(tcase.respStatus, tcase.respBody),
			)

			adapter := &weatherAdapter{
				baseUrl:    LOCALHOST,
				httpClient: &http.Client{},
			}

			resp, err := adapter.getPointDetails(models.Point{
				Latitude:  tcase.latitude,
				Longitude: tcase.longitude,
			})

			assert.Equal(t, 1, httpmock.GetTotalCallCount())

			if tcase.shouldErr {
				// test fail
				assert.NotNil(t, err)
				assert.Nil(t, resp)
				assert.EqualError(t, err, tcase.expectedErr.Error())
			} else {
				// test succeed
				assert.Nil(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, resp.Properties.Forecast, "http://localhost/gridpoints/BOU/35,45/forecast")
			}
		})
	}
}

func TestWeatherAdapter_getForecastDetails(t *testing.T) {
	httpmock.Activate(t)
	defer httpmock.DeactivateAndReset()

	type testcase struct {
		name       string
		shouldErr  bool
		pointResp  models.WSPointResponse
		respBody   string
		respStatus int
	}

	var testcases []testcase = []testcase{
		{
			name: "successful forecast response",
			pointResp: models.WSPointResponse{
				Properties: models.WSPointProperty{
					Forecast: "http://localhost/gridpoints/OKX/35,45/forecast",
				},
			},
			respStatus: 200,
			respBody: `{
				"id": "https://api.weather.gov/gridpoints/OKX/35,45/forecast",
				"properties": {
					"periods": [
						{
							"number": 1,
							"temperature": 72,
							"shortForecast": "Mostly Sunny"
						}
					]
				}
			}`,
		},
		{
			name:      "failed forecast response",
			shouldErr: true,
			pointResp: models.WSPointResponse{
				Properties: models.WSPointProperty{
					Forecast: "http://localhost/gridpoints/INVALID/35,45/forecast",
				},
			},
			respStatus: 404,
			respBody: `{
				"title": "Data Unavailable For Requested Point",
				"type": "https://api.weather.gov/problems/InvalidPoint",
				"status": 404,
				"detail": "Unable to provide data for requested point",
				"instance": "https://api.weather.gov/requests/12345678"
			}`,
		},
	}

	for _, tcase := range testcases {
		t.Run(tcase.name, func(t *testing.T) {
			httpmock.Reset()

			httpmock.RegisterResponder(
				"GET",
				tcase.pointResp.Properties.Forecast,
				httpmock.NewStringResponder(tcase.respStatus, tcase.respBody),
			)

			adapter := &weatherAdapter{
				baseUrl:    LOCALHOST,
				httpClient: &http.Client{},
			}

			resp, err := adapter.getForecastDetails(&tcase.pointResp)

			assert.Equal(t, 1, httpmock.GetTotalCallCount())

			if tcase.shouldErr {
				assert.NotNil(t, err)
				assert.Nil(t, resp)
				assert.Contains(t, err.Error(), "Error requesting forecast details")
			} else {
				assert.Nil(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, 1, resp.Properties.Periods[0].Num)
				assert.Equal(t, 72, resp.Properties.Periods[0].Temp)
			}
		})
	}
}
