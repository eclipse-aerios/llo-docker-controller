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

package controller

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudevents/sdk-go/v2/event"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/registry"
	"github.com/docker/go-connections/nat"
	"github.com/eclipse-aerios/llo-docker-controller/config"
)

func (c *Controller) CreateContainerConfig(eventContext event.EventContext, eventData *Action) *container.Config {
	labels := CreateLabels(eventContext, eventData)
	envVars := CreateEnvVars(eventData)
	cliArgs := CreateCliArgs(eventData)
	exposedPorts := nat.PortSet{}
	if eventData.NetworkOverlay == (NetworkOverlay{}) {
		exposedPorts = CreateExposedNetworkPorts(eventData)
	}

	containerConfig := &container.Config{
		Image:        eventData.Image,
		Labels:       labels,
		Env:          envVars,
		Cmd:          cliArgs,
		ExposedPorts: exposedPorts,
	}
	return containerConfig
}

func CreateHostConfig(eventContext event.EventContext, eventData *Action) *container.HostConfig {
	var restartPolicy container.RestartPolicy
	if eventData.IsJob {
		restartPolicy = container.RestartPolicy{
			Name:              container.RestartPolicyOnFailure,
			MaximumRetryCount: 2,
		}
	} else {
		restartPolicy = container.RestartPolicy{
			Name: container.RestartPolicyAlways,
		}
	}

	hostConfig := &container.HostConfig{
		RestartPolicy: restartPolicy,
		Privileged:    eventData.Privileged,
		PortBindings:  nat.PortMap{},
	}
	if eventData.NetworkOverlay != (NetworkOverlay{}) {
		// share network namespace with the WG container
		wgContainerName := fmt.Sprintf("%s-%s-%s-wg", config.ContainerNamePrefix, eventData.Service, eventData.Component)
		hostConfig.NetworkMode = container.NetworkMode("container:" + wgContainerName)
	} else {
		if eventData.ExposePorts {
			hostConfig.PortBindings = CreatePortBindings(eventData)
		}
	}
	return hostConfig
}

func CreateImagePullOptions(eventData *Action) (image.PullOptions, error) {
	pullOptions := image.PullOptions{}
	if eventData.ImageRegistry != (ImageRegistry{}) {
		// TODO check if image belongs to a private registry
		authConfig := registry.AuthConfig{
			Username: eventData.ImageRegistry.Username,
			Password: eventData.ImageRegistry.Password,
		}
		encodedJSON, err := json.Marshal(authConfig)
		if err != nil {
			return pullOptions, err
		}
		authStr := base64.URLEncoding.EncodeToString(encodedJSON)
		pullOptions.RegistryAuth = authStr
	}
	return pullOptions, nil
}

func CreateEnvVars(eventData *Action) []string {
	envVars := []string{}
	for _, e := range eventData.EnvVars {
		envVars = append(envVars, e.Key+"="+e.Value)
	}
	return envVars
}

func CreateCliArgs(eventData *Action) []string {
	cliArgs := []string{}
	for _, e := range eventData.CliArgs {
		cliArgs = append(cliArgs, e.Key)
		if e.Value != "" {
			cliArgs = append(cliArgs, e.Value)
		}
	}
	return cliArgs
}

func CreateExposedNetworkPorts(eventData *Action) nat.PortSet {
	ports := nat.PortSet{}
	for _, port := range eventData.Ports {
		ports[nat.Port(fmt.Sprintf("%d/%s", port.Number, strings.ToLower(port.Protocol)))] = struct{}{}
	}
	return ports
}

func CreatePortBindings(eventData *Action) nat.PortMap {
	ports := nat.PortMap{}
	for _, port := range eventData.Ports {
		ports[nat.Port(fmt.Sprintf("%d/%s", port.Number, strings.ToLower(port.Protocol)))] = []nat.PortBinding{
			{
				HostIP:   "0.0.0.0",
				HostPort: fmt.Sprintf("%d", port.Number),
			},
		}
	}
	return ports
}
