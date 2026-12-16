// Copyright (c) 2024 Contributors to the Eclipse Foundation
//
// See the NOTICE file(s) distributed with this work for additional
// information regarding copyright ownership.
//
// This program and the accompanying materials are made available under
// the terms of the Apache License, Version 2.0, which is available at
// https://www.apache.org/licenses/LICENSE-2.0
//
// SPDX-License-Identifier: Apache-2.0

package nats

import (
	"context"
	"fmt"
	"log"

	"github.com/nats-io/nats.go/jetstream"
)

func (nc *NatsClient) CreateConsumer(ctx context.Context, subject string, ieId string) (consumer jetstream.Consumer, err error) {
	consumer, err = nc.Stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Name:    ieId,
		Durable: ieId,
		// InactiveThreshold: 10 * time.Millisecond,
		// InactiveThreshold: 10 * time.Minute,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		// log.Fatalf("Error creating consumer: %v", err)
		return nil, err
	}
	log.Println("Created or updated consumer", consumer.CachedInfo().Name)
	return
}

func (nc *NatsClient) InitializeConsumer(consumer jetstream.Consumer) (consumeContext jetstream.ConsumeContext, err error) {
	// consumeContext, err = consumer.Consume(GetConsumerHandler())
	consumeContext, err = consumer.Consume(func(msg jetstream.Msg) {
		fmt.Println("====================================")
		fmt.Printf("Received message from subject %q\n", msg.Subject())
		// fmt.Printf("Received message headers: %s\n", msg.Headers())
		fmt.Println("Received message headers:")
		for key, values := range msg.Headers() {
			fmt.Printf("----> %s: %s\n", key, values[0])
		}
		nc.DockerController.ProcessMessage(msg)

		// ACK -> before the message processing??
		// TODO check if DoubleAck or waiting to finish message processing before sending the ACK blocks the consumer (allow parallel processing?)
		msg.DoubleAck(context.Background())
	})
	if err != nil {
		// log.Printf("Error setting consumer handler: %v", err)
		return nil, err
	}
	return
}
