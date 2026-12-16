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
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/volume"
)

func (d *DockerClient) CreateVolume(volumeOptions volume.CreateOptions) error {
	_, err := d.Client.VolumeCreate(context.Background(), volumeOptions)
	if err != nil {
		// log.Printf("Error creating Docker volume: %v", err)
		return err
	}
	return nil
}

func (d *DockerClient) DeleteVolume(volumeId string) error {
	err := d.Client.VolumeRemove(context.Background(), volumeId, true)
	return err
}

func (d *DockerClient) CreateVolumeFromFile(filePath string, targetPath string, volumeOptions volume.CreateOptions) error {
	// volumeName := "wg-config"
	volume, err := d.Client.VolumeCreate(context.Background(), volumeOptions)
	if err != nil {
		log.Printf("Error creating Docker volume: %v", err)
		return err
	}

	fmt.Println("Docker volume created:", volume.Name)

	// Copy the WireGuard config file into the volume
	err = d.CopyFileToVolume(filePath, targetPath, volume.Name)
	if err != nil {
		log.Printf("Error copying WireGuard config to volume: %v", err)
		return err
	}

	// fmt.Println("WireGuard config copied to volume")
	return nil
}

func (d *DockerClient) CopyFileToVolume(filePath string, targetPath string, volumeName string) error {
	ctx := context.Background()

	// Start a temporary container to access the volume
	containerConfig := &container.Config{
		Image: "alpine",
		Cmd:   []string{"sh", "-c", "sleep 5"}, // sleep 10
	}
	fmt.Println("volume name " + volumeName)
	containerHostConfig := &container.HostConfig{
		Mounts: []mount.Mount{
			{
				Type:   mount.TypeVolume,
				Source: volumeName,
				// Target: "/config",
				Target: targetPath,
			},
		},
	}

	containerID, err := d.RunContainer("", image.PullOptions{}, containerConfig, containerHostConfig)
	if err != nil {
		fmt.Println("Error creating container")
		fmt.Println(err)
		return err
	}

	// Copy the file into the container's mounted volume
	tarFile, err := fileToTar(filePath)
	if err != nil {
		return err
	}
	err = d.Client.CopyToContainer(ctx, containerID, targetPath, tarFile, container.CopyToContainerOptions{})
	if err != nil {
		return err
	}

	// Stop and remove the temporary container (at this point is not needed as the container stops after 10 seconds)
	// err = d.Client.ContainerRemove(ctx, containerID, container.RemoveOptions{})
	// err = d.Client.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: true})

	err = d.DeleteContainer(containerID)
	if err != nil {
		return err
	}

	return nil
}

func fileToTar(filePath string) (*bytes.Buffer, error) {
	buf := new(bytes.Buffer)
	tw := tar.NewWriter(buf)

	// Open the source file
	file, err := os.Open(filePath)
	if err != nil {
		log.Printf("Error opening file: %v", err)
		return nil, err
	}
	defer file.Close()

	// Get file info
	info, err := file.Stat()
	if err != nil {
		log.Printf("Error stating file: %v", err)
		return nil, err
	}

	// Write the file header
	header := &tar.Header{
		Name: info.Name(),
		Size: info.Size(),
		Mode: 0600,
	}
	if err := tw.WriteHeader(header); err != nil {
		log.Printf("Error writing tar header: %v", err)
		return nil, err
	}

	// Copy file data
	_, err = io.Copy(tw, file)
	if err != nil {
		log.Printf("Error copying file data: %v", err)
		return nil, err
	}

	// Close tar writer
	tw.Close()
	return buf, nil
}
