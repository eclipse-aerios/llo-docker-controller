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
	"fmt"
	"log"

	"github.com/docker/docker/api/types"
	containertypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
)

func (d *DockerClient) ListContainers() error {
	ctx := context.Background()
	// log.Println("Retrieving the running Docker containers...")
	containers, err := d.Client.ContainerList(ctx, containertypes.ListOptions{})
	if err != nil {
		log.Printf("Error retrieving Docker containers: %v\n", err)
		return err
	}

	for _, container := range containers {
		fmt.Printf("ID: %s, Name: %s, Image: %s, Status: %s\n", container.ID, container.Names[0], container.Image, container.Status)
	}
	return nil
}

func (d *DockerClient) ListServiceComponentsContainers() error {
	ctx := context.Background()
	// log.Println("Retrieving the running Docker containers that are aerOS service components...")
	filterArgs := filters.NewArgs()
	filterArgs.Add("label", fmt.Sprintf("%s=%s", "managed-by", "aeros-project.eu"))
	containers, err := d.Client.ContainerList(ctx, containertypes.ListOptions{
		Filters: filterArgs,
	})
	if err != nil {
		log.Printf("Error retrieving Docker containers that are aeriOS service components: %v\n", err)
		return err
	}

	for _, container := range containers {
		fmt.Printf("ID: %s, Name: %s, Image: %s, Status: %s\n", container.ID, container.Names[0], container.Image, container.Status)
	}
	return nil
}

func (d *DockerClient) ListImages() error {
	ctx := context.Background()
	log.Println("Retrieving the stored Docker images...")
	images, err := d.Client.ImageList(ctx, image.ListOptions{})
	if err != nil {
		// log.Println("Error retrieving Docker images: %v", err)
		return err
	}

	for _, image := range images {
		imageName := "none"
		if len(image.RepoTags) > 0 {
			imageName = image.RepoTags[0]
		}
		fmt.Printf("ID: %s, Name: %s, Size: %d, Creation date: %d\n", image.ID, imageName, image.Size, image.Created)
	}
	return nil
}

func (d *DockerClient) GetContainerDetails(containerId string) (types.ContainerJSON, error) {
	ctx := context.Background()

	containerInfo, err := d.Client.ContainerInspect(ctx, containerId)
	return containerInfo, err
}

func (d *DockerClient) ContainerExists(containerId string) bool {
	ctx := context.Background()
	_, err := d.Client.ContainerInspect(ctx, containerId)
	if err != nil {
		return false
	} else {
		return true
	}
}
