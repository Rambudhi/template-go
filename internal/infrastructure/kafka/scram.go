package kafka

import (
	"crypto/sha256"

	"github.com/IBM/sarama"
	"github.com/xdg-go/scram"
)

// MySCRAMClient implements sarama.SCRAMClient using the xdg-go/scram library
type MySCRAMClient struct {
	*scram.Client
	*scram.ClientConversation
	scram.HashGeneratorFcn
}

func scramClientGenerator() sarama.SCRAMClient {
	return &MySCRAMClient{HashGeneratorFcn: sha256.New}
}

// Begin implements sarama.SCRAMClient.
func (m *MySCRAMClient) Begin(userName string, password string, authzID string) error {
	client, err := m.HashGeneratorFcn.NewClient(userName, password, authzID)
	if err != nil {
		return err
	}
	m.Client = client
	m.ClientConversation = m.Client.NewConversation()
	return nil
}

// Step implements sarama.SCRAMClient.
func (m *MySCRAMClient) Step(challenge string) (response string, err error) {
	return m.ClientConversation.Step(challenge)
}

// Done implements sarama.SCRAMClient.
func (m *MySCRAMClient) Done() bool {
	return m.ClientConversation.Done()
}
