package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"text/template"
)

type BuildJSON struct {
	ServiceName string               `json:"ServiceName"`
	ServiceType string               `json:"ServiceType"`
	Dockerfile  *BuildJSONDockerfile `json:"Dockerfile"`
}

type BuildJSONDockerfile struct {
	InstallCommand      string   `json:"InstallCommand"`
	PreInstallCommands  []string `json:"PreInstallCommands"`
	PostInstallCommands []string `json:"PostInstallCommands"`
}

func main() {
	var configFilePath string
	flag.StringVar(&configFilePath, "config", "./build.json", "Path to a JSON config file")
	flag.Parse()

	file, err := os.ReadFile(configFilePath)
	checkErr(err, fmt.Sprintf("read file: %v\n", err))

	var buildConfig BuildJSON
	err = json.Unmarshal([]byte(file), &buildConfig)
	checkErr(err, fmt.Sprintf("json unmarshal: %v\n", err))

	dockerfile, err := os.ReadFile("./templates/Dockerfile")
	checkErr(err, fmt.Sprintf("read docker file: %v\n", err))

	tmpl, err := template.New("Dockerfile").Parse(string(dockerfile))
	checkErr(err, fmt.Sprintf("template parse: %v\n", err))

	f, err := os.OpenFile("Dockerfile", os.O_WRONLY|os.O_CREATE, 0600)
	checkErr(err, fmt.Sprintf("create file: %v\n", err))
	defer f.Close()

	err = tmpl.Execute(f, buildConfig)
	checkErr(err, fmt.Sprintf("template execute: %v\n", err))
}

func checkErr(err error, s string) {
	if err != nil {
		fmt.Println(s)
		os.Exit(1)
	}
}
