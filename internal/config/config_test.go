package config

import (
	"reflect"
	"testing"
	"time"
)

func TestLoadRejectsBadEnv(t *testing.T) {
	tests := []struct{ name, key, value string }{
		{"timeout не число", "LINKCHECK_TIMEOUT", "abc"},
		{"timeout ноль", "LINKCHECK_TIMEOUT", "0s"},
		{"parallel ноль", "LINKCHECK_PARALLEL", "0"},
		{"brokers пустые", "LINKCHECK_KAFKA_BROKERS", ","},
		{"timeout отрицательный", "LINKCHECK_TIMEOUT", "-1s"},
		{"parallel отрицательный", "LINKCHECK_PARALLEL", "-1"},
		{"parallel не число", "LINKCHECK_PARALLEL", "abc"},
		{"brokers пробелы", "LINKCHECK_KAFKA_BROKERS", "   "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.key, tt.value)
			_, err := Load()
			if err == nil {
				t.Fatalf("ожидали ошибку")
			}
		})
	}
}

func TestDefaultEnv(t *testing.T) {
	t.Setenv("LINKCHECK_TIMEOUT", "")
	t.Setenv("LINKCHECK_PARALLEL", "")
	t.Setenv("LINKCHECK_DB", "")
	t.Setenv("LINKCHECK_RABBIT_URL", "")
	t.Setenv("LINKCHECK_KAFKA_BROKERS", "")

	got, err := Load()
	if err != nil {
		t.Fatalf("не удалось загрузить конфиг: %v", err)
	}

	want := Default()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("получили %+v, ожидали %+v", got, want)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("LINKCHECK_TIMEOUT", "2s")
	t.Setenv("LINKCHECK_PARALLEL", "8")
	t.Setenv("LINKCHECK_DB", "test.db")
	t.Setenv("LINKCHECK_RABBIT_URL", "amqp://localhost:5672/")
	t.Setenv("LINKCHECK_KAFKA_BROKERS", "a:9092, b:9092")

	got, err := Load()
	if err != nil {
		t.Fatalf("не удалось загрузить конфиг: %v", err)
	}

	want := Config{
		Timeout:      2 * time.Second,
		Parallel:     8,
		DBPath:       "test.db",
		RabbitURL:    "amqp://localhost:5672/",
		KafkaBrokers: []string{"a:9092", "b:9092"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("получили %+v, ожидали %+v", got, want)
	}
}
