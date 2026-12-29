package testkit

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type KafkaInstance struct {
	Brokers   []string
	container testcontainers.Container
}

func (k *KafkaInstance) Close(ctx context.Context) error {
	if k == nil || k.container == nil {
		return nil
	}
	if err := k.container.Terminate(ctx); err != nil {
		return fmt.Errorf("terminate kafka container: %w", err)
	}
	return nil
}

func pickHostPort() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port), nil
}

func StartKafka(ctx context.Context) (*KafkaInstance, error) {
	hostPort, err := pickHostPort()
	if err != nil {
		return nil, fmt.Errorf("pick kafka host port: %w", err)
	}

	advertisedAddr := "127.0.0.1:" + hostPort

	req := testcontainers.ContainerRequest{
		Image:        "apache/kafka:4.4.0",
		ExposedPorts: []string{"9092/tcp"},
		Env: map[string]string{
			"KAFKA_NODE_ID":                                  "1",
			"KAFKA_PROCESS_ROLES":                            "broker,controller",
			"KAFKA_CONTROLLER_QUORUM_VOTERS":                 "1@localhost:9093",
			"KAFKA_LISTENERS":                                "INTERNAL://0.0.0.0:29092,EXTERNAL://0.0.0.0:9092,CONTROLLER://0.0.0.0:9093",
			"KAFKA_ADVERTISED_LISTENERS":                     "INTERNAL://localhost:29092,EXTERNAL://" + advertisedAddr,
			"KAFKA_LISTENER_SECURITY_PROTOCOL_MAP":           "CONTROLLER:PLAINTEXT,INTERNAL:PLAINTEXT,EXTERNAL:PLAINTEXT",
			"KAFKA_INTER_BROKER_LISTENER_NAME":               "INTERNAL",
			"KAFKA_CONTROLLER_LISTENER_NAMES":                "CONTROLLER",
			"KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR":         "1",
			"KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR": "1",
			"KAFKA_TRANSACTION_STATE_LOG_MIN_ISR":            "1",
			"KAFKA_NUM_PARTITIONS":                           "3",
			"KAFKA_AUTO_CREATE_TOPICS_ENABLE":                "false",
			"KAFKA_LOG_DIRS":                                 "/var/lib/kafka/data",
		},
		HostConfigModifier: func(hc *container.HostConfig) {
			port := network.MustParsePort("9092/tcp")
			hc.PortBindings = network.PortMap{
				port: []network.PortBinding{
					{
						HostIP:   netip.MustParseAddr("127.0.0.1"),
						HostPort: hostPort,
					},
				},
			}
		},
		WaitingFor: wait.ForListeningPort("9092/tcp").WithStartupTimeout(60 * time.Second),
	}

	ctr, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, fmt.Errorf("start kafka container: %w", err)
	}

	inst := &KafkaInstance{
		Brokers:   []string{advertisedAddr},
		container: ctr,
	}

	deadline := time.Now().Add(30 * time.Second)
	for {
		code, _, execErr := ctr.Exec(ctx, []string{
			"/opt/kafka/bin/kafka-topics.sh",
			"--bootstrap-server", "localhost:29092",
			"--list",
		})
		if execErr == nil && code == 0 {
			break
		}
		if time.Now().After(deadline) {
			_ = ctr.Terminate(ctx)
			return nil, fmt.Errorf("kafka broker not ready for topic commands: %w", execErr)
		}
		time.Sleep(500 * time.Millisecond)
	}

	return inst, nil
}

func (k *KafkaInstance) EnsureTopics(ctx context.Context, topics []string, partitions int) error {
	if k == nil || k.container == nil {
		return fmt.Errorf("kafka instance is required")
	}
	if partitions <= 0 {
		partitions = 3
	}

	for _, topic := range topics {
		topic = strings.TrimSpace(topic)
		if topic == "" {
			continue
		}
		code, _, err := k.container.Exec(ctx, []string{
			"/opt/kafka/bin/kafka-topics.sh",
			"--bootstrap-server", "localhost:29092",
			"--create",
			"--if-not-exists",
			"--topic", topic,
			"--partitions", fmt.Sprintf("%d", partitions),
			"--replication-factor", "1",
		})
		if err != nil {
			return fmt.Errorf("create topic %q: %w", topic, err)
		}
		if code != 0 {
			return fmt.Errorf("create topic %q: exit code %d", topic, code)
		}
	}
	return nil
}
