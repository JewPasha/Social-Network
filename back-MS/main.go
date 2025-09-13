package main

import (
	"backend-microservice/pkg/app"
	"flag"
	"fmt"
)

var (
	port int
	path string
)

func main() {

	flag.IntVar(&port, "port", 8080, "Specify the app port.")
	flag.Parse()

	a := new(app.App)
	err := a.Run(port)
	if err != nil {
		panic(err)
	}
	fmt.Println("Application runs")

}
