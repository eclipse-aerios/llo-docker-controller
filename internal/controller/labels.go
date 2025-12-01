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
