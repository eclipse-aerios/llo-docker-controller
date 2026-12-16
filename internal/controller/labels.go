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
	"fmt"

	"github.com/cloudevents/sdk-go/v2/event"
)

// TODO include app.docker.io. prefix? (e.g. app.docker.io.name)
func CreateLabels(eventContext event.EventContext, eventData *Action) map[string]string {
	labels := make(map[string]string)
	labels["name"] = eventData.Component
	labels["instance"] = fmt.Sprintf("urn_ngsi-ld_Service_%s_Component_%s", eventData.Service, eventData.Component)
	labels["part-of"] = eventData.Service
	labels["crd"] = eventContext.GetID()            // CRD ID
	labels["created-by"] = eventContext.GetSource() // LLO ID
	labels["managed-by"] = "aeros-project.eu"
	return labels
}

func CreateWgLabels(eventContext event.EventContext, eventData *Action) map[string]string {
	labels := make(map[string]string)
	labels["name"] = eventData.Component + "-wg"
	labels["instance"] = fmt.Sprintf("urn_ngsi-ld_Service_%s_Component_%s_wg", eventData.Service, eventData.Component)
	labels["part-of"] = eventData.Service
	labels["crd"] = eventContext.GetID()            // CRD ID
	labels["created-by"] = eventContext.GetSource() // LLO ID
	labels["managed-by"] = "aeros-project.eu"
	return labels
}
