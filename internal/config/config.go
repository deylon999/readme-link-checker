package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Timeout      time.Duration
	Parallel     int
	DBPath       string
	RabbitURL    string
	KafkaBrokers []string
}

func Default() Config {
	return Config{
		Timeout:      5 * time.Second,
		Parallel:     4,
		DBPath:       "linkcheck.db",
		RabbitURL:    "amqp://guest:guest@localhost:5672/",
		KafkaBrokers: []string{"localhost:9092"},
	}
}

func Load() (Config, error) {
	cfg := Default()

	if raw := os.Getenv("LINKCHECK_TIMEOUT"); raw != "" {
		timeout, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("LINKCHECK_TIMEOUT: %w", err)
		}
		cfg.Timeout = timeout
	}

	if parallel := os.Getenv("LINKCHECK_PARALLEL"); parallel != "" {
		convParallel, err := strconv.Atoi(parallel)
		if err != nil {
			return Config{}, fmt.Errorf("LINKCHECK_PARALLEL: %w", err)
		}

		cfg.Parallel = convParallel
	}

	if dbPath := os.Getenv("LINKCHECK_DB"); dbPath != "" {
		cfg.DBPath = dbPath
	}

	if rabbitURL := os.Getenv("LINKCHECK_RABBIT_URL"); rabbitURL != "" {
		cfg.RabbitURL = rabbitURL
	}

	if kafkaBrokers := os.Getenv("LINKCHECK_KAFKA_BROKERS"); kafkaBrokers != "" {
		var brokers []string
		for _, broker := range strings.Split(kafkaBrokers, ",") {
			broker = strings.TrimSpace(broker)
			if broker != "" {
				brokers = append(brokers, broker)
			}
		}

		cfg.KafkaBrokers = brokers
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if c.Timeout <= 0 {
		return errors.New("LINKCHECK_TIMEOUT: значение должно быть больше нуля")
	}
	if c.Parallel <= 0 {
		return errors.New("LINKCHECK_PARALLEL: значение должно быть больше нуля")
	}
	if len(c.KafkaBrokers) == 0 {
		return errors.New("LINKCHECK_KAFKA_BROKERS: пустой список")
	}
	return nil
}
