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

const (
	ActionCreate = "create"
	ActionDelete = "delete"
	ActionUpdate = "update"
)

type Action struct {
	Component string `json:"component"`
	Service   string `json:"service"`
	Action    string `json:"action"`
	Image     string `json:"image,omitempty"`
	// Configuration to use a private container image registry
	ImageRegistry ImageRegistry `json:"imageRegistry,omitempty"`
	// Deploy as a "K8s Job"
	IsJob bool `json:"isJob,omitempty"`
	// Ports to expose
	Ports []NetworkPort `json:"ports,omitempty"`
	// Expose the network ports outside the node
	ExposePorts bool `json:"exposePorts,omitempty"`
	// Environment variables
	EnvVars []KeyValue `json:"envVars,omitempty"`
	// CLI arguments
	CliArgs []KeyValue `json:"cliArgs,omitempty"`
	// Privileged opt
	Privileged bool `json:"privileged,omitempty"`
	// aeriOS network overlay configuration
	NetworkOverlay NetworkOverlay `json:"networkOverlay,omitempty"`
}

type KeyValue struct {
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
}

type NetworkPort struct {
	// Expose the network port outside the node
	// Expose       bool   `json:"expose"`
	// ExternalPort int32  `json:"externalPort,omitempty"`
	Number   int32  `json:"number,omitempty"`
	Protocol string `json:"protocol,omitempty"`
}

type ImageRegistry struct {
	// Full url of the OCI image registry
	// Url string `json:"url,omitempty"`
	// User credentials
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

type NetworkOverlay struct {
	InternalIp          string `json:"internalIp,omitempty"`
	Dns                 string `json:"dns,omitempty"`
	PublicKey           string `json:"publicKey,omitempty"`
	PrivateKey          string `json:"privateKey,omitempty"`
	Endpoint            string `json:"endpoint,omitempty"`
	Mtu                 int    `json:"mtu,omitempty"`
	AllowedIps          string `json:"allowedIps,omitempty"`
	PersistentKeepalive int    `json:"persistentKeepalive,omitempty"`
}

type Labels struct {
}
