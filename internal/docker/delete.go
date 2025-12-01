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
