package appcontext

type AppConfig struct {
	NWSConfig NWSConfig
}

type NWSConfig struct {
	BaseUrl string `yaml:"baseUrl"`
}
