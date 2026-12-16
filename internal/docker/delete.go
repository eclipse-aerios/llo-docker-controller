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
	"log"

	"github.com/docker/docker/api/types/container"
)

func (d *DockerClient) DeleteContainer(containerId string) error {
	ctx := context.Background()
	err := d.StopContainer(containerId)
	if err != nil {
		return err
	}
	log.Printf("Stopped container with ID %s\n", containerId)
	err = d.Client.ContainerRemove(ctx, containerId, container.RemoveOptions{})
	log.Printf("Removed container with ID %s\n", containerId)
	return err
}

func (d *DockerClient) StopContainer(containerId string) error {
	ctx := context.Background()
	err := d.Client.ContainerStop(ctx, containerId, container.StopOptions{})
	return err
}
