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

package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

var AppEnv string
var NatsBrokerUrl string
var LloId string
var IeId string
var Subject string

// Its value changes depending of APP_ENV ("./wgconfig" for development, "/wgconfig" for production)
var WgConfigFilesPath string

const ContainerNamePrefix = "aeros-service"

const (
	ClientConfigVolumeName     = "wg-config"
	WireguardImage             = "ghcr.io/linuxserver/wireguard"
	DefaultMtu                 = 1420
	DefaultPersistentKeepalive = 25
)

func LoadEnvVars() {
	var isAppEnvPresent bool
	var isNatsBrokerUrlPresent bool
	var isLloIdPresent bool
	var isIeIdPresent bool

	AppEnv, isAppEnvPresent = os.LookupEnv("APP_ENV")
	if !isAppEnvPresent || AppEnv == "" {
		AppEnv = "development"
	}
	log.Println("Docker controller environment mode: " + AppEnv)
	// DEV Load environment variables from .env file -> change the "envFile" variable to use a specific file -> Uncomment
	WgConfigFilesPath = "/wgconfig"
	if AppEnv != "production" {
		const envsFolder = ""
		const envFile = ""
		log.Println("Not in production mode, so loading env vars from the local file " + envsFolder + envFile + ".env")
		if err := godotenv.Load(envsFolder + envFile + ".env"); err != nil {
			log.Fatalf("Error loading .env file: %v", err)
		}
		WgConfigFilesPath = "./wgconfig"
	}

	NatsBrokerUrl, isNatsBrokerUrlPresent = os.LookupEnv("NATS_URL")
	if !isNatsBrokerUrlPresent || NatsBrokerUrl == "" {
		log.Fatal("NATS broker URL is not set")
	}
	LloId, isLloIdPresent = os.LookupEnv("LLO_ID")
	if !isLloIdPresent || LloId == "" {
		log.Fatal("LLO_ ID is not set")
	}
	IeId, isIeIdPresent = os.LookupEnv("IE_ID")
	if !isIeIdPresent || IeId == "" {
		log.Fatal("IE ID is not set")
	}

	Subject = fmt.Sprintf("events-docker.%s", IeId)

}
