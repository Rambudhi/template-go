package constants

var (
	topicHealthCheck    string
	topicHealthCheckDLQ string
)

// ValidateKafkaTopics validate all kafka topics that should be set.
func ValidateKafkaTopics() {
	emptyString := func(str string) bool {
		return str == ""
	}

	invalid := emptyString(topicHealthCheck) ||
		emptyString(topicHealthCheckDLQ)

	if invalid {
		panic("missing one of the topics")
	}
}

// SetKafkaTopicHealthCheck sets the kafka topic.
// Multiple calls result in panic.
//
// DLQ topic is automatically by appending "-DLQ" to the topic
func SetKafkaTopicHealthCheck(topic string) {
	if topicHealthCheck != "" {
		panic("topicHealthCheck set more than once")
	}

	topicHealthCheck = topic
	topicHealthCheckDLQ = topic + "-DLQ"
}

func GetKafkaTopicHealthCheck() string {
	return topicHealthCheck
}

func GetKafkaTopicHealthCheck_DLQ() string {
	return topicHealthCheckDLQ
}
