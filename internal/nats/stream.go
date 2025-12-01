package nats

import (
	"context"
	"log"
	"strings"

	"github.com/nats-io/nats.go/jetstream"
)

// UNUSED
func GetStream(jetstream jetstream.JetStream, name string, ctx context.Context) (stream jetstream.Stream, err error) {
	stream, err = jetstream.Stream(ctx, name)
	if err != nil {
		// log.Fatalf("Error retrieving stream: %v", err)
		return
	}
	return
}

func (nc *NatsClient) PrintStreamInfo(ctx context.Context) {
	streamInfo, err := nc.Stream.Info(ctx)
	if err != nil {
		log.Fatalf("Error retrieving stream info: %v", err)
	}
	// log.Println("Stream state: ")
	// log.Println(streamInfo.State)
	log.Println("Stream configuration:")
	log.Println("----> Name: " + streamInfo.Config.Name)
	log.Println("----> Description: " + streamInfo.Config.Description)
	log.Println("----> Subjects: " + strings.Join(streamInfo.Config.Subjects, ","))
	// log.Println(streamInfo.Config)
	consumers := nc.Stream.ListConsumers(ctx)
	log.Println("List of available consumers for the stream:")
	for cons := range consumers.Info() {
		log.Println("--> Consumer name: " + cons.Name)
		log.Println("----> Filter subject: " + cons.Config.FilterSubject)
		log.Println("----> Ack policy: " + cons.Config.AckPolicy.String())
	}
}
