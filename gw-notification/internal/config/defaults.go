package config

const (
	DefaultMongoURI        = "mongodb://localhost:27017"
	DefaultMongoDB         = "notifications"
	DefaultMongoCollection = "large_transfers"
	DefaultKafkaBrokers    = "localhost:9092"
	DefaultKafkaTopic      = "large-transfers"
	DefaultKafkaGroupID    = "notification-service-group"
	DefaultAppName         = "gw-notification"
	DefaultLogLevel        = "info"
)