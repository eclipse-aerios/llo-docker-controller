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
	"bytes"
	"fmt"
	"html/template"
	"os"

	"github.com/cloudevents/sdk-go/v2/event"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/volume"
	"github.com/docker/go-connections/nat"
	"github.com/eclipse-aerios/llo-docker-controller/config"
)

const wgConfigTemplate = `[Interface]
PrivateKey = {{.PrivateKey}}
Address = {{.InternalIp}}
DNS = {{.Dns}}
MTU = {{.Mtu}}

[Peer]
PublicKey = {{.PublicKey}}
AllowedIPs = {{.AllowedIps}}
Endpoint = {{.Endpoint}}
PersistentKeepalive = {{.PersistentKeepalive}}
`

func generateWireGuardConfig(containerName string, networkOverlay NetworkOverlay) error {
	// Parse template
	tmpl, err := template.New("wgConfig").Parse(wgConfigTemplate)
	if err != nil {
		return err
	}

	// Create a buffer to store the rendered template
	var renderedConfig bytes.Buffer
	if err := tmpl.Execute(&renderedConfig, networkOverlay); err != nil {
		return err
	}

	// Create folder in host and write to a file inside the folder
	err = os.MkdirAll(config.WgConfigFilesPath+"/"+containerName, 0755)
	if err != nil {
		return err
	}
	filePath := config.WgConfigFilesPath + "/" + containerName + "/wg0.conf"

	return os.WriteFile(filePath, renderedConfig.Bytes(), 0600)
}

func deleteWireGuardConfig(containerName string) error {
	return os.RemoveAll(config.WgConfigFilesPath + "/" + containerName)
}

func (c *Controller) CreateWireguardConfigVolume(eventData *Action) error {
	containerName := fmt.Sprintf("%s-%s-%s", config.ContainerNamePrefix, eventData.Service, eventData.Component)
	err := generateWireGuardConfig(containerName, eventData.NetworkOverlay)
	if err != nil {
		return err
	}
	wgConfigVolumeName := containerName + "-wg-config"
	wgConfigVolumeOptions := volume.CreateOptions{
		Name: wgConfigVolumeName,
		Labels: map[string]string{
			"name":       eventData.Component,
			"part-of":    eventData.Service,
			"instance":   fmt.Sprintf("urn_ngsi-ld_Service_%s_Component_%s", eventData.Service, eventData.Component),
			"managed-by": "aeros-project.eu",
		},
	}
	filePath := config.WgConfigFilesPath + "/" + containerName + "/wg0.conf"
	err = c.DockerClient.CreateVolumeFromFile(filePath, "/config", wgConfigVolumeOptions)
	if err != nil {
		return err
	}
	return nil
}

func (c *Controller) CreateWgContainerConfig(eventContext event.EventContext, eventData *Action) *container.Config {
	labels := CreateWgLabels(eventContext, eventData)
	envVars := []string{
		"WG_DISABLE_IPV6=yes",
	}
	exposedPorts := CreateExposedNetworkPorts(eventData)
	containerConfig := &container.Config{
		Image:        config.WireguardImage,
		Labels:       labels,
		Env:          envVars,
		ExposedPorts: exposedPorts,
	}
	return containerConfig
}

func CreateWgHostConfig(containerName string, eventData *Action) *container.HostConfig {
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

	exposedPorts := nat.PortMap{}
	if eventData.ExposePorts {
		exposedPorts = CreatePortBindings(eventData)
	}
	hostConfig := &container.HostConfig{
		RestartPolicy: restartPolicy,
		Privileged:    true,
		PortBindings:  exposedPorts,
		CapAdd:        []string{"NET_ADMIN", "SYS_MODULE"},
		Mounts: []mount.Mount{
			{
				Type:   mount.TypeVolume,
				Source: containerName + "-wg-config",
				Target: "/config/wg_confs",
			},
		},
	}
	return hostConfig
}
