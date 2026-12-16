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
	"github.com/docker/docker/client"
)

type DockerClient struct {
	Client *client.Client
}

func NewDockerClient() (*DockerClient, error) {
	// ctx := context.Background()

	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &DockerClient{
		Client: cli,
	}, nil
}
