package main

import "websocketimplementation/api"

func main() {
	server := api.NewServer()

	server.Start()
	
}
