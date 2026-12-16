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

package docker

import (
	"context"
	"io"
	"log"
	"os"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
)

func (d *DockerClient) RunContainer(name string, imagePullOptions image.PullOptions, containerConfig *container.Config, hostConfig *container.HostConfig) (string, error) {
	ctx := context.Background()

	out, err := d.Client.ImagePull(ctx, containerConfig.Image, imagePullOptions)
	if err != nil {
		log.Println(err)
		return "", err
	}
	defer out.Close()
	io.Copy(os.Stdout, out)

	// TODO check platform
	resp, err := d.Client.ContainerCreate(ctx, containerConfig, hostConfig, &network.NetworkingConfig{}, nil, name)
	if err != nil {
		return "", err
	}
	log.Printf("Created container with ID %s\n", resp.ID)

	if err := d.Client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		log.Printf("Failed to start container with ID %s\n", resp.ID)
		return "", err
	}
	log.Printf("Started container with ID %s\n", resp.ID)

	// TODO publish in NATS a deployment confirmation message
	return resp.ID, nil
}
