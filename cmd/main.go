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

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/eclipse-aerios/llo-docker-controller/config"
	"github.com/eclipse-aerios/llo-docker-controller/internal/controller"
	"github.com/eclipse-aerios/llo-docker-controller/internal/docker"
	"github.com/eclipse-aerios/llo-docker-controller/internal/nats"
)

// TODO crate a watcher to control containers status
func main() {
	log.Println("Setting up the aeriOS Docker controller...")
	// Load environment variables
	config.LoadEnvVars()

	// Create the Docker client
	dockerClient, err := docker.NewDockerClient()
	if err != nil {
		log.Fatalf("Error creating the Docker client: %v", err)
	}
	defer dockerClient.Client.Close()

	// Create the Docker controller with the Docker client
	dockerController := &controller.Controller{
		DockerClient: dockerClient,
	}

	// List Docker containers and images
	log.Println("Retrieving the running Docker containers...")
	dockerClient.ListContainers()
	log.Println("Retrieving the deployed aeriOS service components...")
	dockerClient.ListServiceComponentsContainers()
	// dockerClient.ListImages()

	// Create a context to manage JetStream API
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create new NATS client
	natsClient, err := nats.NewNatsClient(ctx, dockerController)
	if err != nil {
		log.Fatalf("Error creating NATS client: %v", err)
	}
	// defer natsClient.Conn.Close()
	defer natsClient.Conn.Drain()

	// Print NATS stream info
	natsClient.PrintStreamInfo(ctx)

	// Create the NATS consumer
	consumer, err := natsClient.CreateConsumer(ctx, config.Subject, config.IeId)
	if err != nil {
		log.Fatalf("Error creating NATS consumer: %v", err)
	}
	consumeContext, err := natsClient.InitializeConsumer(consumer)
	defer consumeContext.Stop()
	if err != nil {
		log.Fatalf("Error initializing NATS consumer: %v", err)
	}

	// Handle graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop // Wait here until a termination signal is received

	log.Println("Shutting down the aeriOS Docker controller...")
}
