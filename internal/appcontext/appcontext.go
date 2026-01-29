package appcontext

import (
	"context"
	"log"

	"github.com/skyluk/forecast-api/internal/adapters/weather"
)

const (
	EnvDev   = "developement"
	EnvTest  = "test"
	EnvStage = "staging"
	EnvProd  = "production"

	defaultNWSBaseUrl = "https://api.weather.gov"
)

type CloudEnv struct {
	DeployedEnv string // e.g. development, test, stage, production
}

type AppContext interface {
	GetCloudEnv() CloudEnv
	GetLogger() *log.Logger
	GetAppConfig() *AppConfig
	GetWeatherAdapter() weather.WeatherAdapter
}

type appContext struct {
	context    context.Context
	cancelFunc context.CancelFunc
	env        CloudEnv
	logger     *log.Logger
	config     *AppConfig
	nwsAdapter weather.WeatherAdapter
}

var appcontext = newAppContext()

// newAppContext initializes a new appContext
func newAppContext() *appContext {
	ctx, cancel := context.WithCancel(context.Background())

	// get deployed env
	cloudEnv := CloudEnv{DeployedEnv: EnvDev}

	// TODO: parse configuration from file
	config := &AppConfig{
		NWSConfig: NWSConfig{
			BaseUrl: defaultNWSBaseUrl,
		},
	}

	// TODO: setup real logging, etc
	logger := log.Default()

	// Initialize NWS API Adapter
	weather, err := weather.NewWeatherAdapter(ctx, config.NWSConfig.BaseUrl)
	if err != nil {
		logger.Fatalf("Error initializing NWS weather adapter: %v", err)
	}

	return &appContext{
		context:    ctx,
		cancelFunc: cancel,
		env:        cloudEnv,
		logger:     logger,
		config:     config,
		nwsAdapter: weather,
	}
}

func (c *appContext) GetCloudEnv() CloudEnv {
	return c.env
}

func (c *appContext) GetLogger() *log.Logger {
	return c.logger
}

func (c *appContext) GetAppConfig() *AppConfig {
	return c.config
}

func (c *appContext) GetWeatherAdapter() weather.WeatherAdapter {
	return c.nwsAdapter
}

func GetAppContext() AppContext {
	if appcontext == nil {
		newAppContext()
	}

	return appcontext
}
