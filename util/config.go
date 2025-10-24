package util

import "github.com/spf13/viper"

type Config struct {
	Workers     int32  `mapstructure:"WORKERS"`
	DbDriver    string `mapstructure:"DB_DRIVER"`
	DbSource    string `mapstructure:"DB_SOURCE"`
	Address     string `mapstructure:"ADDRESS"`
	GatherBatch int64  `mapstructure:"GATHER_BATCH"`
	UpsertBatch int64  `mapstructure:"UPSERT_BATCH"`
}

func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}
