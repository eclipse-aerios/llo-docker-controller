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
	"encoding/json"
	"fmt"
	"log"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/cloudevents/sdk-go/v2/event"
	"github.com/docker/docker/api/types/image"
	"github.com/eclipse-aerios/llo-docker-controller/config"
	"github.com/eclipse-aerios/llo-docker-controller/internal/docker"
	"github.com/nats-io/nats.go/jetstream"
)

type Controller struct {
	DockerClient *docker.DockerClient
}

func (c *Controller) ProcessMessage(msg jetstream.Msg) {
	fmt.Printf("Received message raw content: %s\n", string(msg.Data()))
	// 1. Check JSON validity
	msgParsed := &cloudevents.Event{}
	if json.Valid(msg.Data()) {
		log.Println("Message data has a proper JSON format")
		unmarshalErr := json.Unmarshal(msg.Data(), msgParsed)
		if unmarshalErr != nil {
			log.Printf("Error unmarshalling message: %v", unmarshalErr)
		} else {
			// 2. Unmarshall CloudEvent message
			err := msgParsed.Validate()
			if err != nil {
				log.Printf("CloudEvent validation failed: %v", err)
			} else {
				log.Println("Message is a valid CloudEvent")
				log.Println(msgParsed.Context)
				// 3. Unmarshall CloudEvent data
				eventData := &Action{}
				unmarshalErr = json.Unmarshal(msgParsed.Data(), &eventData)
				if unmarshalErr != nil {
					log.Fatalf("Error unmarshalling CloudEvent data: %v", err)
				} else {
					log.Println("CloudEvent data:")
					log.Println("----> Service: " + eventData.Service)
					log.Println("----> Component: " + eventData.Component)
					log.Println("----> Action: " + eventData.Action)
					log.Println("----> Image: " + eventData.Image)

					// 4. Handle the action
					err = c.HandleAction(msgParsed.Context, eventData)
					if err != nil {
						log.Printf("Error handling the action: %v", err)
					}
				}
			}
		}
	} else {
		log.Println("Message data has not a proper JSON format")

		// Run a sample NGINX container
		// containerId, err := c.DockerClient.RunContainer()
		// if err != nil {
		// 	log.Printf("Error running the container: %v", err)
		// }
		// log.Printf("Deployed container with ID %s\n", containerId)
		// err = c.DockerClient.DeleteContainer(containerId)
		// if err != nil {
		// 	log.Printf("Error removing the container: %v", err)
		// }
	}
}

func (c *Controller) HandleAction(eventContext event.EventContext, eventData *Action) error {
	switch eventData.Action {
	case ActionCreate:
		return c.HandleCreate(eventContext, eventData)
	case ActionDelete:
		return c.HandleDelete(eventContext, eventData)
	case ActionUpdate:
		return c.HandleUpdate(eventContext, eventData)
	}
	return nil
}

func (c *Controller) HandleCreate(eventContext event.EventContext, eventData *Action) error {
	log.Println("Creation action")
	log.Println("Creating container configuration...")
	containerName := fmt.Sprintf("%s-%s-%s", config.ContainerNamePrefix, eventData.Service, eventData.Component)
	containerConfig := c.CreateContainerConfig(eventContext, eventData)
	containerHostConfig := CreateHostConfig(eventContext, eventData)
	imagePullOptions, err := CreateImagePullOptions(eventData)
	if err != nil {
		return err
	}

	// Currently the Wireguard sidecar container is not created if the component is a job
	if eventData.NetworkOverlay != (NetworkOverlay{}) && !eventData.IsJob {
		err := c.CreateWireguardConfigVolume(eventData)
		if err != nil {
			return err
		}
		wgContainerName := fmt.Sprintf("%s-%s-%s-wg", config.ContainerNamePrefix, eventData.Service, eventData.Component)
		wgContainerConfig := c.CreateWgContainerConfig(eventContext, eventData)
		wgContainerHostConfig := CreateWgHostConfig(containerName, eventData)
		wgContainerId, err := c.DockerClient.RunContainer(wgContainerName, image.PullOptions{}, wgContainerConfig, wgContainerHostConfig)
		if err != nil {
			log.Printf("Error running the WG container: %v", err)
		}
		log.Printf("Deployed WG container with ID %s linked to Service Component %s\n", wgContainerId, eventData.Component)
	}
	log.Println("Deploying and running the container...")
	containerId, err := c.DockerClient.RunContainer(containerName, imagePullOptions, containerConfig, containerHostConfig)
	log.Printf("Deployed container with ID %s linked to Service Component %s\n", containerId, eventData.Component)
	if err != nil {
		log.Printf("Error running the container: %v", err)
	}
	return err
}

func (c *Controller) HandleDelete(eventContext event.EventContext, eventData *Action) error {
	log.Println("Deletion action")
	log.Println("Removing the container...")

	// Delete service component container
	// TODO also delete volumes and ¿networks?
	containerName := fmt.Sprintf("%s-%s-%s", config.ContainerNamePrefix, eventData.Service, eventData.Component)
	err := c.DockerClient.DeleteContainer(containerName)
	if err != nil {
		log.Printf("Error Removing the container: %v", err)
	}
	log.Printf("Deleted container with linked to Service Component %s\n", eventData.Component)

	// Check first if the sidecar container exists
	wgContainerName := fmt.Sprintf("%s-%s-%s-wg", config.ContainerNamePrefix, eventData.Service, eventData.Component)
	if c.DockerClient.ContainerExists(wgContainerName) {
		// Delete Wireguard sidecar container
		err = c.DockerClient.DeleteContainer(wgContainerName)
		if err != nil {
			log.Printf("Error Removing the WG container: %v", err)
		}
		log.Printf("Deleted WG container linked to Service Component %s\n", eventData.Component)

		// Delete Wireguard volume
		volumeName := containerName + "-wg-config"
		err = c.DockerClient.DeleteVolume(volumeName)
		if err != nil {
			log.Printf("Error Removing the WG volume: %v", err)
		}
		log.Printf("Deleted volume with the WG configuration linked to Service Component %s\n", eventData.Component)

	} else {
		log.Println("There's no WG sidecar container to delete")
	}
	// Delete WG config folder
	err = deleteWireGuardConfig(containerName)
	if err != nil {
		log.Printf("Error Removing the WG config from the host: %v", err)
	}
	log.Printf("Deleted WG config from the host linked to Service Component %s\n", eventData.Component)

	return err
}

func (c *Controller) HandleUpdate(eventContext event.EventContext, eventData *Action) error {
	log.Println("Update action")
	log.Println("Removing the container to recreate it...")
	containerName := fmt.Sprintf("%s-%s-%s", config.ContainerNamePrefix, eventData.Service, eventData.Component)
	var err error
	if c.DockerClient.ContainerExists(containerName) {
		err = c.DockerClient.DeleteContainer(containerName)
		log.Printf("Deleted container with linked to Service Component %s\n", eventData.Component)
		if err != nil {
			log.Printf("Error Removing the container: %v", err)
			return err
		}
	}

	// Check first if the sidecar container exists
	wgContainerName := fmt.Sprintf("%s-%s-%s-wg", config.ContainerNamePrefix, eventData.Service, eventData.Component)
	if c.DockerClient.ContainerExists(wgContainerName) {
		// Delete Wireguard sidecar container
		err = c.DockerClient.DeleteContainer(wgContainerName)
		if err != nil {
			log.Printf("Error Removing the WG container: %v", err)
		}
		log.Printf("Deleted WG container linked to Service Component %s\n", eventData.Component)

		// Delete Wireguard volume
		volumeName := containerName + "-wg-config"
		err = c.DockerClient.DeleteVolume(volumeName)
		if err != nil {
			log.Printf("Error Removing the WG volume: %v", err)
		}
		log.Printf("Deleted volume with the WG configuration linked to Service Component %s\n", eventData.Component)
	}

	log.Println("Creating container configuration...")
	containerConfig := c.CreateContainerConfig(eventContext, eventData)
	containerHostConfig := CreateHostConfig(eventContext, eventData)
	imagePullOptions, err := CreateImagePullOptions(eventData)
	if err != nil {
		return err
	}

	// (Re)Create the Wireguard sidecar container
	if eventData.NetworkOverlay != (NetworkOverlay{}) {
		log.Println("Recreating the the Wireguard sidecar container...")
		err := c.CreateWireguardConfigVolume(eventData)
		if err != nil {
			return err
		}
		wgContainerName := fmt.Sprintf("%s-%s-%s-wg", config.ContainerNamePrefix, eventData.Service, eventData.Component)
		wgContainerConfig := c.CreateWgContainerConfig(eventContext, eventData)
		wgContainerHostConfig := CreateWgHostConfig(containerName, eventData)
		wgContainerId, err := c.DockerClient.RunContainer(wgContainerName, image.PullOptions{}, wgContainerConfig, wgContainerHostConfig)
		if err != nil {
			log.Printf("Error running the WG container: %v", err)
		}
		log.Printf("Deployed WG container with ID %s linked to Service Component %s\n", wgContainerId, eventData.Component)
	}

	log.Println("Recreating the container...")
	containerId, err := c.DockerClient.RunContainer(containerName, imagePullOptions, containerConfig, containerHostConfig)
	log.Printf("Updated container with ID %s linked to Service Component %s\n", containerId, eventData.Component)
	if err != nil {
		log.Printf("Error updating the container: %v", err)
	}
	return nil
}
