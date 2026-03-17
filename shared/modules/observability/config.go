package observability

type Config struct {
	ReadinessPath        string `mapstructure:"readinessPath"`
	LivenessPath         string `mapstructure:"livenessPath"`
	MetricsPath          string `mapstructure:"metricsPath"`
	CheckIntervalSeconds int    `mapstructure:"checkIntervalSeconds"`
	MetricsPort          int    `mapstructure:"metricsPort"`
	ProbingPort          int    `mapstructure:"probingPort"`
	OTLPEndpoint         string `mapstructure:"otlpEndpoint"`
	LogSpans             bool   `mapstructure:"logSpans"` // Not implemented in OTLP directly, but can plug in console exporter
}
