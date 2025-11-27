package main

import (
	"github.com/ovh/go-ovh/ovh"
	"os"
	"log"
)

func main() {
	if len(os.Args) != 3 {
		log.Println("Usage : ./ovh-ip-failover <ip_bloc> <service_name>")
		log.Println("Example: ./ovh-ip-failover 5.6.7.8 ns123456789.ip-5-6-7-8.eu")
		os.Exit(1)
	}

	ipBloc := os.Args[1]
	serviceName := os.Args[2]

	client, err := ovh.NewEndpointClient("ovh-eu")

	if err != nil {
		log.Printf("Error: %q\n", err)
		os.Exit(0)
	}

	err = client.Get("/dedicated/server/"+serviceName+"/ipCanBeMovedTo?ip="+ipBloc, nil)
	if err != nil {
		log.Fatalf("IP block can't be moved to the specified service: %v", err)
		os.Exit(1)
	}

	var ipInfo struct {
		IP    string `json:"ip"`
		RoutedTo struct {
			ServiceName string `json:"serviceName"`
		} `json:"routedTo"`
	}

	err = client.Get("/ip/"+ipBloc, &ipInfo)
	if err != nil {
		log.Fatalf("Failed to get IP information: %v", err)
		os.Exit(1)
	}

	log.Printf("IP %s is currently routed to %s\n", ipInfo.IP, ipInfo.RoutedTo)

	if ipInfo.RoutedTo.ServiceName == serviceName {
		log.Printf("IP %s is already routed to %s. No action needed.\n", ipInfo.IP, serviceName)
		os.Exit(0)
	}

	log.Printf("Routing IP %s to %s...\n", ipInfo.IP, serviceName)

	body := map[string]string{
		"ip": ipBloc,
	}

	var ipMoveResponse struct {
		TaskID int64 `json:"taskId"`
	}

	err = client.Post("/dedicated/server/"+serviceName+"/ipMove", body, ipMoveResponse)
	if err != nil {
		log.Fatalf("Failed to move IP: %v", err)
		os.Exit(1)
	}

	log.Printf("The request to move IP %s to %s has been successfully submitted.\n", ipInfo.IP, serviceName)
}
