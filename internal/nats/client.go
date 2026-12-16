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
	"log"

	"github.com/eclipse-aerios/llo-docker-controller/config"
	"github.com/eclipse-aerios/llo-docker-controller/internal/controller"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type NatsClient struct {
	Conn             *nats.Conn
	JetStream        jetstream.JetStream
	Stream           jetstream.Stream
	DockerController *controller.Controller
}

func NewNatsClient(ctx context.Context, dockerController *controller.Controller) (*NatsClient, error) {
	log.Println("Connecting to the NATS broker...")
	nc, err := nats.Connect(config.NatsBrokerUrl)
	if err != nil {
		log.Printf("Error connecting to NATS: %v", err)
		return nil, err
	}

	newJS, _ := jetstream.New(nc)
	log.Println("Connected")

	// Get the current stream configuration
	stream, err := newJS.Stream(ctx, config.LloId)
	if err != nil {
		log.Printf("Error retrieving stream: %v", err)
		return nil, err
	}

	return &NatsClient{
		Conn:             nc,
		JetStream:        newJS,
		Stream:           stream,
		DockerController: dockerController,
	}, nil

}
