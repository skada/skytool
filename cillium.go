package main

import (
	"github.com/cilium/cilium/api/v1/models"
	cillium "github.com/cilium/cilium/pkg/client"
)

type CiliumEndpointMap map[string]struct{}

func InitializeCiliumClient() (*cillium.Client, error) {
	client, err := cillium.NewDefaultClient()
	if err != nil {
		return nil, err
	}
	return client, nil
}

func GetCiliumEndpoints(client *cillium.Client) (CiliumEndpointMap, error) {
	// endpoints, err := client.EndpointList()
	endpoints := []*models.Endpoint{
		{
			ID: int64(12345),
			Status: &models.EndpointStatus{
				ExternalIdentifiers: &models.EndpointIdentifiers{
					K8sNamespace: "default",
					K8sPodName:   "busybox",
				},
			},
		},
		{
			ID: int64(67890),
			Status: &models.EndpointStatus{
				ExternalIdentifiers: &models.EndpointIdentifiers{
					K8sNamespace: "kube-system",
					K8sPodName:   "nginx-pod",
				},
			},
		},
	}

	ciliumEndpoints := make(CiliumEndpointMap)
	for _, ep := range endpoints {
		if ep.Status != nil && ep.Status.ExternalIdentifiers != nil {
			uniqueKey := ep.Status.ExternalIdentifiers.K8sNamespace + "/" + ep.Status.ExternalIdentifiers.K8sPodName
			ciliumEndpoints[uniqueKey] = struct{}{}
		}

	}
	return ciliumEndpoints, nil
}
