package config

import "github.com/spf13/viper"

type conf struct {
	LimitConfiguration    int    `mapstructure:"LIMIT_CONFIGURATION"`
	LimitByIP             uint64 `mapstructure:"LIMIT_BY_IP"`
	LimitByIPTimeframe    uint64 `mapstructure:"LIMIT_BY_IP_TIMEFRAME_SECONDS"`
	LimitByToken          uint64 `mapstructure:"LIMIT_BY_TOKEN"`
	LimitByTokenTimeframe uint64 `mapstructure:"LIMIT_BY_TOKEN_TIMEFRAME_SECONDS"`
	RedisHost             string `mapstructure:"REDIS_HOST"`
}

func LoadConfig(path string) (*conf, error) {
	var cfg *conf
	viper.SetConfigName("app_config")
	viper.SetConfigType("env")
	viper.AddConfigPath(path)
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}

	err = viper.Unmarshal(&cfg)
	if err != nil {
		panic(err)
	}

	return cfg, err
}
