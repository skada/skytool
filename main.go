package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func processPods(pods *v1.PodList, clientset *kubernetes.Clientset, ciliumEndpoints CiliumEndpointMap, skipNamespaces map[string]bool) {
	for _, pod := range pods.Items {
		wg := sync.WaitGroup{}
		defer wg.Wait()
		// Skip pods in the specified namespaces
		if skipNamespaces[pod.Namespace] {
			continue
		}

		uniqueKey := pod.Namespace + "/" + pod.Name
		if _, exists := ciliumEndpoints[uniqueKey]; exists {
			fmt.Println("Skipping ", uniqueKey)
			continue
		}

		fmt.Println("Killing pod: ", uniqueKey)
		go KillPod(clientset, pod.Namespace, pod.Name, &wg)

	}
}

func main() {
	kubeconfig := GetKubeConfigPath()
	// create the clientset
	clientset, err := InitializeKubeClient(kubeconfig)
	if err != nil {
		panic(err.Error())
	}

	ciliumClient, err := InitializeCiliumClient()
	if err != nil {
		panic(err.Error())
	}
	_ = ciliumClient // Currently not used, but initialized for future use

	//Namespaces to skip to prevent suicide and killing the cluster
	skipNamespaces := map[string]bool{
		"kube-system": true,
		"skytool":     true,
	}

	for {
		startTime := time.Now()
		pods, err := clientset.CoreV1().Pods(metav1.NamespaceAll).List(context.TODO(), metav1.ListOptions{})

		//TODO: Record metrics for pod count, CPU and memory usage

		if err != nil {
			// Should not panic afterall
			panic(err.Error())
		}
		ciliumEndpoints, err := GetCiliumEndpoints(ciliumClient)
		if err != nil {
			// Should not panic afterall
			panic(err.Error())
		}

		processPods(pods, clientset, ciliumEndpoints, skipNamespaces)

		finishTime := time.Now()
		duration := finishTime.Sub(startTime)
		fmt.Printf("Loop duration: %s\n\n", duration)

		//TODO: Record metrics of the loop runtime

		// Sleep for 30 seconds before the next iteration
		time.Sleep(30 * time.Second)
	}
}
