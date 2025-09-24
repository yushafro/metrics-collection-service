package main

import "github.com/yushafro/metrics-collection-service/internal/agent"

func main() {
	agent.InitClient()

	select {}
}
